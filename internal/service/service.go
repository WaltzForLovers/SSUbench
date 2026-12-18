package service

import (
	"context"

	"github.com/FelixWinchester/ssubench/internal/domain"
	"github.com/google/uuid"
)

type AuthService interface {
	Register(ctx context.Context, input RegisterInput) (*domain.User, error)
	Login(ctx context.Context, input LoginInput) (string, error)
	Token(ctx context.Context, userID uuid.UUID, role domain.Role) (string, error)
}

type UserService interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	List(ctx context.Context, limit, offset int) ([]*domain.User, error)
	Block(ctx context.Context, adminID, userID uuid.UUID) error
	Unblock(ctx context.Context, adminID, userID uuid.UUID) error
	SetDisplayName(ctx context.Context, userID uuid.UUID, name string) error
}

type TaskService interface {
	Create(ctx context.Context, input CreateTaskInput) (*domain.Task, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	List(ctx context.Context, viewerID uuid.UUID, status string, limit, offset int) ([]*domain.Task, error)
	ListByUser(ctx context.Context, viewerID uuid.UUID, view string, limit, offset int) ([]*domain.Task, error)
	CountByUser(ctx context.Context, viewerID uuid.UUID) (map[string]int64, error)
	UpdateDraft(ctx context.Context, customerID, taskID uuid.UUID, input UpdateTaskInput) error
	Publish(ctx context.Context, customerID, taskID uuid.UUID) error
	Cancel(ctx context.Context, customerID, taskID uuid.UUID) error
	MarkCompleted(ctx context.Context, executorID, taskID uuid.UUID, input SubmitWorkInput) error
	Confirm(ctx context.Context, customerID, taskID uuid.UUID) error
}

type BidService interface {
	Create(ctx context.Context, input CreateBidInput) (*domain.Bid, error)
	ListByTask(ctx context.Context, taskID, viewerID uuid.UUID, limit, offset int) ([]*domain.Bid, error)
	ListByExecutor(ctx context.Context, executorID uuid.UUID, limit, offset int) ([]*domain.Bid, error)
	Accept(ctx context.Context, customerID, taskID, bidID uuid.UUID) error
}

type PaymentService interface {
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.Payment, error)
}

// Input structs

type RegisterInput struct {
	Email       string      `json:"email"    validate:"required,email"`
	Password    string      `json:"password" validate:"required,min=6"`
	Role        domain.Role `json:"role"     validate:"required,oneof=customer executor"`
	DisplayName string      `json:"display_name" validate:"omitempty,min=2,max=80"`
}

type LoginInput struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type CreateTaskInput struct {
	CustomerID  uuid.UUID `validate:"required"`
	Title       string    `json:"title"       validate:"required,min=3,max=255"`
	Description string    `json:"description" validate:"required,min=10"`
	Reward      int64     `json:"reward"      validate:"required,min=1"`
}

type UpdateTaskInput struct {
	Title       string `json:"title" validate:"required,min=3,max=255"`
	Description string `json:"description" validate:"required,min=10"`
	Reward      int64  `json:"reward" validate:"required,min=1"`
}

type CreateBidInput struct {
	TaskID     uuid.UUID `validate:"required"`
	ExecutorID uuid.UUID `validate:"required"`
	Comment    string    `json:"comment" validate:"max=1000"`
}

type SubmitWorkInput struct {
	Note string `json:"note" validate:"required,min=10,max=2000"`
	URL  string `json:"url" validate:"omitempty,http_url,max=2048"`
}
