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
	ID             uuid.UUID  `db:"id" json:"id"`
	CustomerID     uuid.UUID  `db:"customer_id" json:"customer_id"`
	CustomerName   string     `db:"customer_name" json:"customer_name,omitempty"`
	Title          string     `db:"title" json:"title"`
	Description    string     `db:"description" json:"description"`
	Reward         int64      `db:"reward" json:"reward"`
	Status         TaskStatus `db:"status" json:"status"`
	ExecutorID     *uuid.UUID `db:"executor_id" json:"executor_id"`
	ExecutorName   string     `db:"executor_name" json:"executor_name,omitempty"`
	SubmissionNote string     `db:"submission_note" json:"submission_note,omitempty"`
	SubmissionURL  string     `db:"submission_url" json:"submission_url,omitempty"`
	RewardReserved bool       `db:"reward_reserved" json:"reward_reserved"`
	MyBidStatus    *BidStatus `db:"my_bid_status" json:"my_bid_status,omitempty"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at" json:"updated_at"`
}
