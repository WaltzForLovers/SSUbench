package domain

import (
	"time"

	"github.com/google/uuid"
)

type TaskStatus string

const (
	TaskStatusDraft                TaskStatus = "draft"
	TaskStatusPublished            TaskStatus = "published"
	TaskStatusInProgress           TaskStatus = "in_progress"
	TaskStatusCompleted            TaskStatus = "completed"
	TaskStatusAwaitingConfirmation TaskStatus = "awaiting_confirmation"
	TaskStatusPaid                 TaskStatus = "paid"
	TaskStatusCancelled            TaskStatus = "cancelled"
)

type Task struct {
	ID          uuid.UUID  `db:"id" json:"id"`
	CustomerID  uuid.UUID  `db:"customer_id" json:"customer_id"`
	Title       string     `db:"title" json:"title"`
	Description string     `db:"description" json:"description"`
	Reward      int64      `db:"reward" json:"reward"`
	Status      TaskStatus `db:"status" json:"status"`
	ExecutorID  *uuid.UUID `db:"executor_id" json:"executor_id"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
}
