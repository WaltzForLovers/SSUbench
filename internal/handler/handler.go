package handler

import (
	"net/http"
	"strconv"

	"log/slog"

	"github.com/FelixWinchester/ssubench/internal/domain"
	"github.com/FelixWinchester/ssubench/internal/middleware"
	"github.com/FelixWinchester/ssubench/internal/repo"
	"github.com/FelixWinchester/ssubench/internal/service"
	"github.com/FelixWinchester/ssubench/web"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	auth     service.AuthService
	user     service.UserService
	task     service.TaskService
	bid      service.BidService
	payment  service.PaymentService
	validate *validator.Validate
	log      *slog.Logger
	secret   string
	users    repo.UserRepo
}

func New(
	auth service.AuthService,
	user service.UserService,
	task service.TaskService,
	bid service.BidService,
	payment service.PaymentService,
	log *slog.Logger,
	secret string,
	users repo.UserRepo,
) *Handler {
	return &Handler{
		auth:     auth,
		user:     user,
		task:     task,
		bid:      bid,
		payment:  payment,
		validate: validator.New(),
		log:      log,
		secret:   secret,
		users:    users,
	}
}

func (h *Handler) InitRoutes() http.Handler {
	r := chi.NewRouter()

	// Глобальные middleware
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger(h.log))
	r.Use(middleware.Recover(h.log))

	// Публичные роуты
	r.Post("/auth/register", h.register)
	r.Post("/auth/login", h.login)

	// Защищённые роуты
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(h.secret, h.users))

		// Users
		r.Get("/users/me", h.getMe)
		r.Patch("/users/me", h.setDisplayName)
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(domain.RoleAdmin))
			r.Get("/users", h.listUsers)
			r.Patch("/users/{id}/block", h.blockUser)
			r.Patch("/users/{id}/unblock", h.unblockUser)
		})

		// Tasks
		r.Get("/tasks", h.listTasks)
		r.Get("/tasks/mine", h.listMyTasks)
		r.Get("/tasks/mine/summary", h.myTasksSummary)
		r.Get("/tasks/{id}", h.getTask)
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(domain.RoleCustomer))
			r.Post("/tasks", h.createTask)
			r.Patch("/tasks/{id}", h.updateTask)
			r.Patch("/tasks/{id}/publish", h.publishTask)
			r.Patch("/tasks/{id}/cancel", h.cancelTask)
			r.Patch("/tasks/{id}/confirm", h.confirmTask)
		})
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(domain.RoleExecutor))
			r.Patch("/tasks/{id}/complete", h.completeTask)
		})

		// Bids
		r.Get("/tasks/{id}/bids", h.listBids)
		r.Get("/bids/me", h.listMyBids)
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(domain.RoleExecutor))
			r.Post("/tasks/{id}/bids", h.createBid)
		})
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(domain.RoleCustomer))
			r.Patch("/tasks/{id}/bids/{bid_id}/accept", h.acceptBid)
		})

		// Payments
		r.Get("/payments", h.listPayments)
	})
	r.Handle("/*", http.FileServer(http.FS(web.Static)))

	return r
}

func getPagination(r *http.Request) (limit, offset int) {
	limit = 20
	offset = 0

	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	return limit, offset
}
