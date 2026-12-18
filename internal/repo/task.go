package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/FelixWinchester/ssubench/internal/domain"
	"github.com/georgysavva/scany/v2/pgxscan"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type taskRepo struct {
	db *pgxpool.Pool
}

func NewTaskRepo(db *pgxpool.Pool) TaskRepo {
	return &taskRepo{db: db}
}

func (r *taskRepo) Create(ctx context.Context, task *domain.Task) error {
	query := `
		INSERT INTO tasks (id, customer_id, executor_id, title, description, reward, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(ctx, query,
		task.ID,
		task.CustomerID,
		task.ExecutorID,
		task.Title,
		task.Description,
		task.Reward,
		task.Status,
		task.CreatedAt,
		task.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("taskRepo.Create: %w", err)
	}
	return nil
}

func (r *taskRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	query := `SELECT t.*, c.display_name AS customer_name, COALESCE(e.display_name, '') AS executor_name FROM tasks t JOIN users c ON c.id = t.customer_id LEFT JOIN users e ON e.id = t.executor_id WHERE t.id = $1`

	var task domain.Task
	if err := pgxscan.Get(ctx, r.db, &task, query, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTaskNotFound
		}
		return nil, fmt.Errorf("taskRepo.GetByID: %w", err)
	}
	return &task, nil
}

func (r *taskRepo) List(ctx context.Context, viewerID uuid.UUID, status string, limit, offset int) ([]*domain.Task, error) {
	query := `SELECT t.*, c.display_name AS customer_name, COALESCE(e.display_name, '') AS executor_name FROM tasks t JOIN users c ON c.id = t.customer_id LEFT JOIN users e ON e.id = t.executor_id WHERE (($2 = '' AND (t.status <> 'draft' OR t.customer_id = $1)) OR ($2 = 'published' AND t.status = 'published')) ORDER BY t.created_at DESC LIMIT $3 OFFSET $4`

	var tasks []*domain.Task
	if err := pgxscan.Select(ctx, r.db, &tasks, query, viewerID, status, limit, offset); err != nil {
		return nil, fmt.Errorf("taskRepo.List: %w", err)
	}
	return tasks, nil
}

func (r *taskRepo) ListByUser(ctx context.Context, viewerID uuid.UUID, view string, limit, offset int) ([]*domain.Task, error) {
	query := `SELECT t.*, c.display_name AS customer_name, COALESCE(e.display_name, '') AS executor_name,
		(SELECT b.status FROM bids b WHERE b.task_id = t.id AND b.executor_id = $1) AS my_bid_status
		FROM tasks t JOIN users c ON c.id = t.customer_id LEFT JOIN users e ON e.id = t.executor_id
		WHERE (t.customer_id = $1 OR t.executor_id = $1 OR EXISTS (SELECT 1 FROM bids b WHERE b.task_id = t.id AND b.executor_id = $1))
		AND ($2 = 'all'
			OR ($2 = 'attention' AND t.customer_id = $1 AND t.status IN ('published', 'awaiting_confirmation'))
			OR ($2 = 'done' AND t.customer_id = $1 AND t.status IN ('paid', 'cancelled'))
			OR ($2 = 'pending' AND t.status = 'published' AND EXISTS (SELECT 1 FROM bids b WHERE b.task_id = t.id AND b.executor_id = $1 AND b.status = 'pending'))
			OR ($2 = 'published' AND t.customer_id = $1 AND t.status = 'published')
			OR ($2 = 'in_progress' AND t.status = 'in_progress' AND (t.customer_id = $1 OR t.executor_id = $1))
			OR ($2 = 'awaiting_confirmation' AND t.status = 'awaiting_confirmation' AND (t.customer_id = $1 OR t.executor_id = $1))
			OR ($2 = 'paid' AND t.status = 'paid' AND (t.customer_id = $1 OR t.executor_id = $1)))
		ORDER BY t.created_at DESC, t.id DESC LIMIT $3 OFFSET $4`
	var tasks []*domain.Task
	if err := pgxscan.Select(ctx, r.db, &tasks, query, viewerID, view, limit, offset); err != nil {
		return nil, fmt.Errorf("taskRepo.ListByUser: %w", err)
	}
	return tasks, nil
}

func (r *taskRepo) CountByUser(ctx context.Context, viewerID uuid.UUID) (map[string]int64, error) {
	query := `SELECT
		COUNT(*) AS total,
		COUNT(*) FILTER (WHERE t.customer_id = $1 AND t.status IN ('published', 'awaiting_confirmation') OR t.executor_id = $1 AND t.status = 'in_progress') AS attention,
		COUNT(*) FILTER (WHERE t.customer_id = $1 AND t.status = 'published') AS published,
		COUNT(*) FILTER (WHERE t.status = 'in_progress' AND (t.customer_id = $1 OR t.executor_id = $1)) AS in_progress,
		COUNT(*) FILTER (WHERE t.status = 'awaiting_confirmation' AND (t.customer_id = $1 OR t.executor_id = $1)) AS awaiting_confirmation,
		COUNT(*) FILTER (WHERE t.status = 'paid' AND (t.customer_id = $1 OR t.executor_id = $1)) AS paid,
		COUNT(*) FILTER (WHERE t.customer_id = $1 AND t.status IN ('paid', 'cancelled')) AS done,
		COUNT(*) FILTER (WHERE t.status = 'published' AND EXISTS (SELECT 1 FROM bids b WHERE b.task_id = t.id AND b.executor_id = $1 AND b.status = 'pending')) AS pending
		FROM tasks t WHERE t.customer_id = $1 OR t.executor_id = $1 OR EXISTS (SELECT 1 FROM bids b WHERE b.task_id = t.id AND b.executor_id = $1)`
	var total, attention, published, inProgress, awaiting, paid, done, pending int64
	if err := r.db.QueryRow(ctx, query, viewerID).Scan(&total, &attention, &published, &inProgress, &awaiting, &paid, &done, &pending); err != nil {
		return nil, fmt.Errorf("taskRepo.CountByUser: %w", err)
	}
	return map[string]int64{"all": total, "attention": attention, "published": published, "in_progress": inProgress, "awaiting_confirmation": awaiting, "paid": paid, "done": done, "pending": pending}, nil
}

func (r *taskRepo) UpdateDraft(ctx context.Context, taskID, customerID uuid.UUID, title, description string, reward int64) (bool, error) {
	result, err := r.db.Exec(ctx, `UPDATE tasks SET title = $1, description = $2, reward = $3, updated_at = NOW()
		WHERE id = $4 AND customer_id = $5 AND status = 'draft'`, title, description, reward, taskID, customerID)
	if err != nil {
		return false, fmt.Errorf("taskRepo.UpdateDraft: %w", err)
	}
	return result.RowsAffected() == 1, nil
}

func (r *taskRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) error {
	query := `
		UPDATE tasks
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`
	_, err := r.db.Exec(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("taskRepo.UpdateStatus: %w", err)
	}
	return nil
}

func (r *taskRepo) SubmitWork(ctx context.Context, id uuid.UUID, note, url string) error {
	_, err := r.db.Exec(ctx, `UPDATE tasks SET status = 'awaiting_confirmation', submission_note = $1, submission_url = $2, updated_at = NOW() WHERE id = $3`, note, url, id)
	if err != nil {
		return fmt.Errorf("taskRepo.SubmitWork: %w", err)
	}
	return nil
}

func (r *taskRepo) AssignExecutor(ctx context.Context, taskID, executorID uuid.UUID) error {
	query := `
		UPDATE tasks
		SET executor_id = $1, status = $2, updated_at = NOW()
		WHERE id = $3
	`
	_, err := r.db.Exec(ctx, query, executorID, domain.TaskStatusInProgress, taskID)
	if err != nil {
		return fmt.Errorf("taskRepo.AssignExecutor: %w", err)
	}
	return nil
}
