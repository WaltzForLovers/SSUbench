package domain

import (
	"time"

	"github.com/google/uuid"
)

type BidStatus string

const (
	BidStatusPending  BidStatus = "pending"
	BidStatusAccepted BidStatus = "accepted"
	BidStatusRejected BidStatus = "rejected"
)

type Bid struct {
	ID           uuid.UUID `db:"id" json:"id"`
	TaskID       uuid.UUID `db:"task_id" json:"task_id"`
	ExecutorID   uuid.UUID `db:"executor_id" json:"executor_id"`
	ExecutorName string    `db:"executor_name" json:"executor_name,omitempty"`
	Comment      string    `db:"comment" json:"comment"`
	Status       BidStatus `db:"status" json:"status"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}
