package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/FelixWinchester/ssubench/internal/domain"
	"github.com/FelixWinchester/ssubench/internal/handler"
	"github.com/FelixWinchester/ssubench/internal/repo"
	"github.com/FelixWinchester/ssubench/internal/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

type testApp struct {
	router http.Handler
	db     *pgxpool.Pool
	auth   service.AuthService
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	dsn := os.Getenv("SSUBENCH_TEST_DSN")
	if dsn == "" {
		t.Skip("SSUBENCH_TEST_DSN is not set")
	}
	db, err := pgxpool.New(context.Background(), dsn)
	require.NoError(t, err)
	t.Cleanup(db.Close)
	require.NoError(t, db.Ping(context.Background()))
	users, tasks, bids, payments := repo.NewUserRepo(db), repo.NewTaskRepo(db), repo.NewBidRepo(db), repo.NewPaymentRepo(db)
	auth := service.NewAuthService(users, "http-test-secret", time.Hour, 1000)
	h := handler.New(auth, service.NewUserService(users), service.NewTxTaskService(db, tasks, users, bids, payments), service.NewTxBidService(db, bids, tasks), service.NewPaymentService(payments), slog.New(slog.NewTextHandler(io.Discard, nil)), "http-test-secret", users)
	return &testApp{router: h.InitRoutes(), db: db, auth: auth}
}

func (a *testApp) request(t *testing.T, method, path, token string, body any, status int) map[string]any {
	t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(payload)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	a.router.ServeHTTP(rr, req)
	require.Equal(t, status, rr.Code, "%s %s: %s", method, path, rr.Body.String())
	require.Equal(t, "application/json", rr.Header().Get("Content-Type"))
	var result map[string]any
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &result))
	return result
}

func (a *testApp) register(t *testing.T, role domain.Role) (string, string) {
	t.Helper()
	email := uuid.NewString() + "@example.test"
	result := a.request(t, http.MethodPost, "/auth/register", "", map[string]any{"email": email, "password": "password123", "role": role}, http.StatusCreated)
	data := result["data"].(map[string]any)
	return data["id"].(string), data["token"].(string)
}

func TestHTTP_FullTaskAndPaymentFlow(t *testing.T) {
	a := newTestApp(t)
	ownerID, ownerToken := a.register(t, domain.RoleCustomer)
	executorID, executorToken := a.register(t, domain.RoleExecutor)
	_, otherToken := a.register(t, domain.RoleCustomer)
	_, otherExecutorToken := a.register(t, domain.RoleExecutor)

	created := a.request(t, "POST", "/tasks", ownerToken, map[string]any{"title": "Build a page", "description": "Build a responsive page", "reward": 300}, 201)["data"].(map[string]any)
	taskID := created["id"].(string)
	require.Equal(t, "draft", created["status"])
	require.Equal(t, ownerID, created["customer_id"])
	require.NotContains(t, created, "CustomerID")

	a.request(t, "GET", "/tasks/"+taskID, otherToken, nil, 403)
	otherTasks := a.request(t, "GET", "/tasks", otherToken, nil, 200)["data"].([]any)
	for _, item := range otherTasks {
		require.NotEqual(t, taskID, item.(map[string]any)["id"])
	}
	a.request(t, "POST", "/tasks/"+taskID+"/bids", executorToken, map[string]any{"comment": "Ready"}, 409)
	a.request(t, "PATCH", "/tasks/"+taskID+"/publish", ownerToken, nil, 200)
	a.request(t, "PATCH", "/tasks/"+taskID+"/publish", otherToken, nil, 403)
	bid := a.request(t, "POST", "/tasks/"+taskID+"/bids", executorToken, map[string]any{"comment": "Ready"}, 201)["data"].(map[string]any)
	bidID := bid["id"].(string)
	require.Equal(t, executorID, bid["executor_id"])
	otherBids := a.request(t, "GET", "/tasks/"+taskID+"/bids", otherExecutorToken, nil, 200)["data"].([]any)
	require.Empty(t, otherBids)
	ownerBids := a.request(t, "GET", "/tasks/"+taskID+"/bids", ownerToken, nil, 200)["data"].([]any)
	require.Len(t, ownerBids, 1)
	a.request(t, "PATCH", fmt.Sprintf("/tasks/%s/bids/%s/accept", taskID, bidID), otherToken, nil, 403)
	a.request(t, "PATCH", fmt.Sprintf("/tasks/%s/bids/%s/accept", taskID, bidID), ownerToken, nil, 200)
	reservedProfile := a.request(t, "GET", "/users/me", ownerToken, nil, 200)["data"].(map[string]any)
	require.Equal(t, float64(300), reservedProfile["reserved_balance"])
	a.request(t, "PATCH", "/tasks/"+taskID+"/complete", otherExecutorToken, map[string]any{"note": "The responsive page is ready."}, 403)
	a.request(t, "PATCH", "/tasks/"+taskID+"/complete", executorToken, map[string]any{"note": "The responsive page is ready.", "url": "https://example.com/result"}, 200)
	ready := a.request(t, "GET", "/tasks/"+taskID, ownerToken, nil, 200)["data"].(map[string]any)
	require.Equal(t, "awaiting_confirmation", ready["status"])
	require.Equal(t, "The responsive page is ready.", ready["submission_note"])
	require.Equal(t, "https://example.com/result", ready["submission_url"])
	viewerTask := a.request(t, "GET", "/tasks/"+taskID, otherToken, nil, 200)["data"].(map[string]any)
	require.NotContains(t, viewerTask, "submission_note")
	require.NotContains(t, viewerTask, "submission_url")
	filtered := a.request(t, "GET", "/tasks?status=published", ownerToken, nil, 200)["data"].([]any)
	for _, item := range filtered {
		require.Equal(t, "published", item.(map[string]any)["status"])
	}
	a.request(t, "GET", "/tasks?status=invalid", ownerToken, nil, 400)
	a.request(t, "PATCH", "/tasks/"+taskID+"/confirm", otherToken, nil, 403)
	a.request(t, "PATCH", "/tasks/"+taskID+"/confirm", ownerToken, nil, 200)
	a.request(t, "PATCH", "/tasks/"+taskID+"/confirm", ownerToken, nil, 409)
	paid := a.request(t, "GET", "/tasks/"+taskID, ownerToken, nil, 200)["data"].(map[string]any)
	require.Equal(t, "paid", paid["status"])
	owner := a.request(t, "GET", "/users/me", ownerToken, nil, 200)["data"].(map[string]any)
	executor := a.request(t, "GET", "/users/me", executorToken, nil, 200)["data"].(map[string]any)
	require.Equal(t, float64(700), owner["balance"])
	require.Equal(t, float64(0), owner["reserved_balance"])
	require.Equal(t, float64(1300), executor["balance"])
	payments := a.request(t, "GET", "/payments", ownerToken, nil, 200)["data"].([]any)
	require.Len(t, payments, 1)
	require.Equal(t, float64(300), payments[0].(map[string]any)["amount"])
	otherPayments := a.request(t, "GET", "/payments", otherToken, nil, 200)["data"].([]any)
	require.Empty(t, otherPayments)
	var count int
	require.NoError(t, a.db.QueryRow(context.Background(), `SELECT count(*) FROM payments WHERE task_id=$1`, taskID).Scan(&count))
	require.Equal(t, 1, count)
}

func TestHTTP_MyWorkFiltersAndDraftEditing(t *testing.T) {
	a := newTestApp(t)
	_, ownerToken := a.register(t, domain.RoleCustomer)
	_, anotherToken := a.register(t, domain.RoleCustomer)
	for i := 0; i < 21; i++ {
		a.request(t, "POST", "/tasks", ownerToken, map[string]any{"title": fmt.Sprintf("Other task %d", i), "description": "A complete description", "reward": 100}, 201)
	}
	created := a.request(t, "POST", "/tasks", ownerToken, map[string]any{"title": "Original title", "description": "Original description", "reward": 200}, 201)["data"].(map[string]any)
	id := created["id"].(string)
	updated := map[string]any{"title": "Edited draft", "description": "Updated task description", "reward": 250}
	a.request(t, "PATCH", "/tasks/"+id, anotherToken, updated, 403)
	a.request(t, "PATCH", "/tasks/"+id, ownerToken, map[string]any{"title": "x", "description": "short", "reward": 0}, 400)
	a.request(t, "PATCH", "/tasks/"+id, ownerToken, updated, 200)
	task := a.request(t, "GET", "/tasks/"+id, ownerToken, nil, 200)["data"].(map[string]any)
	require.Equal(t, "Edited draft", task["title"])
	require.Equal(t, float64(250), task["reward"])
	a.request(t, "PATCH", "/tasks/"+id+"/publish", ownerToken, nil, 200)
	a.request(t, "PATCH", "/tasks/"+id, ownerToken, updated, 409)

	summary := a.request(t, "GET", "/tasks/mine/summary", ownerToken, nil, 200)["data"].(map[string]any)
	require.Equal(t, float64(22), summary["all"])
	require.Equal(t, float64(1), summary["published"])
	filtered := a.request(t, "GET", "/tasks/mine?view=published&limit=20", ownerToken, nil, 200)["data"].([]any)
	require.Len(t, filtered, 1)
	require.Equal(t, id, filtered[0].(map[string]any)["id"])
	secondPage := a.request(t, "GET", "/tasks/mine?view=all&limit=20&offset=20", ownerToken, nil, 200)["data"].([]any)
	require.Len(t, secondPage, 2)
	a.request(t, "GET", "/tasks/mine?view=invalid", ownerToken, nil, 400)
}

func TestHTTP_BlockedUserAndRoleAccess(t *testing.T) {
	a := newTestApp(t)
	customerID, customerToken := a.register(t, domain.RoleCustomer)
	_, executorToken := a.register(t, domain.RoleExecutor)
	a.request(t, "POST", "/tasks", executorToken, map[string]any{"title": "A task", "description": "Long description", "reward": 100}, 403)
	a.request(t, "GET", "/users", customerToken, nil, 403)
	a.request(t, "GET", "/users/me", "", nil, 401)
	a.request(t, "GET", "/users/me", "invalid", nil, 401)

	adminID := uuid.New()
	_, err := a.db.Exec(context.Background(), `INSERT INTO users (id,email,password_hash,role,balance) VALUES ($1,$2,'test','admin',0)`, adminID, adminID.String()+"@example.test")
	require.NoError(t, err)
	adminToken, err := a.auth.Token(context.Background(), adminID, domain.RoleAdmin)
	require.NoError(t, err)
	a.request(t, "PATCH", "/users/"+customerID+"/block", adminToken, nil, 200)
	blocked := a.request(t, "GET", "/users/me", customerToken, nil, 401)
	require.Equal(t, "unauthorized", blocked["error"])
	a.request(t, "PATCH", "/users/"+customerID+"/unblock", adminToken, nil, 200)
	a.request(t, "GET", "/users/me", customerToken, nil, 200)
	users := a.request(t, "GET", "/users", adminToken, nil, 200)["data"].([]any)
	for _, user := range users {
		require.NotContains(t, user.(map[string]any), "password_hash")
	}
}

func TestHTTP_MyWorkListsAndWebAssets(t *testing.T) {
	a := newTestApp(t)
	ownerID, ownerToken := a.register(t, domain.RoleCustomer)
	_, otherToken := a.register(t, domain.RoleCustomer)
	_, executorToken := a.register(t, domain.RoleExecutor)
	task := a.request(t, "POST", "/tasks", ownerToken, map[string]any{"title": "Design a page", "description": "Design a responsive page", "reward": 100}, 201)["data"].(map[string]any)
	taskID := task["id"].(string)
	ownerTasks := a.request(t, "GET", "/tasks/mine", ownerToken, nil, 200)["data"].([]any)
	require.Len(t, ownerTasks, 1)
	require.Equal(t, ownerID, ownerTasks[0].(map[string]any)["customer_id"])
	otherTasks := a.request(t, "GET", "/tasks/mine", otherToken, nil, 200)["data"].([]any)
	require.Empty(t, otherTasks)
	a.request(t, "PATCH", "/tasks/"+taskID+"/publish", ownerToken, nil, 200)
	a.request(t, "POST", "/tasks/"+taskID+"/bids", executorToken, map[string]any{"comment": "I can do it"}, 201)
	myBids := a.request(t, "GET", "/bids/me", executorToken, nil, 200)["data"].([]any)
	require.Len(t, myBids, 1)
	require.Equal(t, taskID, myBids[0].(map[string]any)["task_id"])
	a.request(t, "GET", "/bids/me", ownerToken, nil, 403)

	for path, contentType := range map[string]string{"/": "text/html", "/style.css": "text/css", "/app.js": "text/javascript", "/favicon.svg": "image/svg+xml"} {
		req := httptest.NewRequest("GET", path, nil)
		rr := httptest.NewRecorder()
		a.router.ServeHTTP(rr, req)
		require.Equal(t, 200, rr.Code, path)
		require.Contains(t, rr.Header().Get("Content-Type"), contentType, path)
		require.NotEmpty(t, rr.Body.String())
	}
}
