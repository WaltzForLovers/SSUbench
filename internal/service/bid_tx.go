package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/FelixWinchester/ssubench/internal/domain"
	"github.com/FelixWinchester/ssubench/internal/repo"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type txBidService struct {
	*bidService
	db *pgxpool.Pool
}

func NewTxBidService(db *pgxpool.Pool, bidRepo repo.BidRepo, taskRepo repo.TaskRepo) BidService {
	return &txBidService{bidService: &bidService{bidRepo: bidRepo, taskRepo: taskRepo}, db: db}
}

func (s *txBidService) Accept(ctx context.Context, customerID, taskID, bidID uuid.UUID) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("accept bid begin: %w", err)
	}
	defer tx.Rollback(ctx)

	var owner uuid.UUID
	var status domain.TaskStatus
	var reward int64
	err = tx.QueryRow(ctx, `SELECT customer_id, status, reward FROM tasks WHERE id = $1 FOR UPDATE`, taskID).Scan(&owner, &status, &reward)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrTaskNotFound
	}
	if err != nil {
		return fmt.Errorf("accept bid task: %w", err)
	}
	if owner != customerID {
		return domain.ErrForbidden
	}
	if status != domain.TaskStatusPublished {
		return domain.ErrTaskNotPublished
	}

	var executorID uuid.UUID
	var bidStatus domain.BidStatus
	err = tx.QueryRow(ctx, `SELECT executor_id, status FROM bids WHERE id = $1 AND task_id = $2`, bidID, taskID).Scan(&executorID, &bidStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrBidNotFound
	}
	if err != nil {
		return fmt.Errorf("accept bid load: %w", err)
	}
	if bidStatus != domain.BidStatusPending {
		return domain.ErrBidAlreadyAccepted
	}
	reservation, err := tx.Exec(ctx, `UPDATE users SET reserved_balance = reserved_balance + $1, updated_at = NOW() WHERE id = $2 AND balance - reserved_balance >= $1`, reward, owner)
	if err != nil {
		return fmt.Errorf("accept bid reserve points: %w", err)
	}
	if reservation.RowsAffected() != 1 {
		return domain.ErrInsufficientBalance
	}

	if _, err = tx.Exec(ctx, `UPDATE bids SET status = 'accepted', updated_at = NOW() WHERE id = $1`, bidID); err != nil {
		return fmt.Errorf("accept bid update: %w", err)
	}
	if _, err = tx.Exec(ctx, `UPDATE bids SET status = 'rejected', updated_at = NOW() WHERE task_id = $1 AND id <> $2 AND status = 'pending'`, taskID, bidID); err != nil {
		return fmt.Errorf("accept bid reject others: %w", err)
	}
	if _, err = tx.Exec(ctx, `UPDATE tasks SET executor_id = $1, status = 'in_progress', reward_reserved = TRUE, updated_at = NOW() WHERE id = $2`, executorID, taskID); err != nil {
		return fmt.Errorf("accept bid assign: %w", err)
	}
	return tx.Commit(ctx)
}
