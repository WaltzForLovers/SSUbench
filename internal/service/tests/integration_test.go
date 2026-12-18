package tests

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/FelixWinchester/ssubench/internal/domain"
	"github.com/FelixWinchester/ssubench/internal/repo"
	"github.com/FelixWinchester/ssubench/internal/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func integrationDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("SSUBENCH_TEST_DSN")
	if dsn == "" {
		t.Skip("SSUBENCH_TEST_DSN is not set")
	}
	db, err := pgxpool.New(context.Background(), dsn)
	require.NoError(t, err)
	t.Cleanup(db.Close)
	require.NoError(t, db.Ping(context.Background()))
	return db
}

func insertUser(t *testing.T, db *pgxpool.Pool, role domain.Role, balance int64) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := db.Exec(context.Background(), `INSERT INTO users (id, email, password_hash, role, balance) VALUES ($1,$2,'test',$3,$4)`, id, id.String()+"@example.test", role, balance)
	require.NoError(t, err)
	return id
}

func insertTask(t *testing.T, db *pgxpool.Pool, owner, executor uuid.UUID, status domain.TaskStatus, reward int64) uuid.UUID {
	t.Helper()
	id := uuid.New()
	var executorValue any
	if executor != uuid.Nil {
		executorValue = executor
	}
	_, err := db.Exec(context.Background(), `INSERT INTO tasks (id, customer_id, executor_id, title, description, reward, status) VALUES ($1,$2,$3,'Test task','Test description', $4,$5)`, id, owner, executorValue, reward, status)
	require.NoError(t, err)
	return id
}

func TestIntegration_ConfirmOnceUnderConcurrency(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	owner := insertUser(t, db, domain.RoleCustomer, 1000)
	executor := insertUser(t, db, domain.RoleExecutor, 0)
	taskID := insertTask(t, db, owner, executor, domain.TaskStatusAwaitingConfirmation, 300)
	svc := service.NewTxTaskService(db, repo.NewTaskRepo(db), repo.NewUserRepo(db), repo.NewBidRepo(db), repo.NewPaymentRepo(db))

	var wg sync.WaitGroup
	results := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func(i int) { defer wg.Done(); results[i] = svc.Confirm(ctx, owner, taskID) }(i)
	}
	wg.Wait()
	successes := 0
	for _, err := range results {
		if err == nil {
			successes++
		} else {
			require.True(t, errors.Is(err, domain.ErrTaskInvalidStatus), "unexpected error: %v", err)
		}
	}
	require.Equal(t, 1, successes)
	var payerBalance, payeeBalance, paymentCount int64
	require.NoError(t, db.QueryRow(ctx, `SELECT balance FROM users WHERE id=$1`, owner).Scan(&payerBalance))
	require.NoError(t, db.QueryRow(ctx, `SELECT balance FROM users WHERE id=$1`, executor).Scan(&payeeBalance))
	require.NoError(t, db.QueryRow(ctx, `SELECT count(*) FROM payments WHERE task_id=$1`, taskID).Scan(&paymentCount))
	require.Equal(t, int64(700), payerBalance)
	require.Equal(t, int64(300), payeeBalance)
	require.Equal(t, int64(1), paymentCount)
}

func TestIntegration_AcceptOneBidUnderConcurrency(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	owner := insertUser(t, db, domain.RoleCustomer, 1000)
	executorA := insertUser(t, db, domain.RoleExecutor, 0)
	executorB := insertUser(t, db, domain.RoleExecutor, 0)
	taskID := insertTask(t, db, owner, uuid.Nil, domain.TaskStatusPublished, 300)
	bids := []uuid.UUID{uuid.New(), uuid.New()}
	for i, executor := range []uuid.UUID{executorA, executorB} {
		_, err := db.Exec(ctx, `INSERT INTO bids (id, task_id, executor_id) VALUES ($1,$2,$3)`, bids[i], taskID, executor)
		require.NoError(t, err)
	}
	svc := service.NewTxBidService(db, repo.NewBidRepo(db), repo.NewTaskRepo(db))
	var wg sync.WaitGroup
	results := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func(i int) { defer wg.Done(); results[i] = svc.Accept(ctx, owner, taskID, bids[i]) }(i)
	}
	wg.Wait()
	successes := 0
	for _, err := range results {
		if err == nil {
			successes++
		} else {
			require.True(t, errors.Is(err, domain.ErrTaskNotPublished), "unexpected error: %v", err)
		}
	}
	require.Equal(t, 1, successes)
	var accepted int
	require.NoError(t, db.QueryRow(ctx, `SELECT count(*) FROM bids WHERE task_id=$1 AND status='accepted'`, taskID).Scan(&accepted))
	require.Equal(t, 1, accepted)
	var reserved int64
	require.NoError(t, db.QueryRow(ctx, `SELECT reserved_balance FROM users WHERE id=$1`, owner).Scan(&reserved))
	require.Equal(t, int64(300), reserved)
}

func TestIntegration_ReservationsCannotOverspend(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	owner := insertUser(t, db, domain.RoleCustomer, 500)
	executor := insertUser(t, db, domain.RoleExecutor, 0)
	svc := service.NewTxBidService(db, repo.NewBidRepo(db), repo.NewTaskRepo(db))
	tasks := []uuid.UUID{insertTask(t, db, owner, uuid.Nil, domain.TaskStatusPublished, 300), insertTask(t, db, owner, uuid.Nil, domain.TaskStatusPublished, 300)}
	bids := []uuid.UUID{uuid.New(), uuid.New()}
	for i := range tasks {
		_, err := db.Exec(ctx, `INSERT INTO bids (id, task_id, executor_id) VALUES ($1,$2,$3)`, bids[i], tasks[i], executor)
		require.NoError(t, err)
	}
	var wg sync.WaitGroup
	results := make([]error, 2)
	for i := range tasks {
		wg.Add(1)
		go func(i int) { defer wg.Done(); results[i] = svc.Accept(ctx, owner, tasks[i], bids[i]) }(i)
	}
	wg.Wait()
	successes := 0
	for _, err := range results {
		if err == nil {
			successes++
		} else {
			require.ErrorIs(t, err, domain.ErrInsufficientBalance)
		}
	}
	require.Equal(t, 1, successes)
	var balance, reserved int64
	require.NoError(t, db.QueryRow(ctx, `SELECT balance, reserved_balance FROM users WHERE id=$1`, owner).Scan(&balance, &reserved))
	require.Equal(t, int64(500), balance)
	require.Equal(t, int64(300), reserved)
}

func TestIntegration_Visibility(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	owner := insertUser(t, db, domain.RoleCustomer, 1000)
	other := insertUser(t, db, domain.RoleCustomer, 1000)
	executor := insertUser(t, db, domain.RoleExecutor, 0)
	draftID := insertTask(t, db, owner, uuid.Nil, domain.TaskStatusDraft, 100)
	publishedID := insertTask(t, db, owner, uuid.Nil, domain.TaskStatusPublished, 100)
	tasks := repo.NewTaskRepo(db)
	visible, err := tasks.List(ctx, other, "", 100, 0)
	require.NoError(t, err)
	for _, task := range visible {
		require.NotEqual(t, draftID, task.ID)
	}
	visible, err = tasks.List(ctx, owner, "", 100, 0)
	require.NoError(t, err)
	foundDraft := false
	for _, task := range visible {
		if task.ID == draftID {
			foundDraft = true
		}
	}
	require.True(t, foundDraft)

	bidID := uuid.New()
	_, err = db.Exec(ctx, `INSERT INTO bids (id, task_id, executor_id) VALUES ($1,$2,$3)`, bidID, publishedID, executor)
	require.NoError(t, err)
	bids := repo.NewBidRepo(db)
	ownerBids, err := bids.ListByTask(ctx, publishedID, owner, 20, 0)
	require.NoError(t, err)
	require.Len(t, ownerBids, 1)
	otherBids, err := bids.ListByTask(ctx, publishedID, other, 20, 0)
	require.NoError(t, err)
	require.Empty(t, otherBids)
	executorBids, err := bids.ListByTask(ctx, publishedID, executor, 20, 0)
	require.NoError(t, err)
	require.Len(t, executorBids, 1)
}
