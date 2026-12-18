package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleCustomer Role = "customer"
	RoleExecutor Role = "executor"
	RoleAdmin    Role = "admin"
)

type User struct {
	ID              uuid.UUID `db:"id" json:"id"`
	Email           string    `db:"email" json:"email"`
	DisplayName     string    `db:"display_name" json:"display_name"`
	PasswordHash    string    `db:"password_hash" json:"-"`
	Role            Role      `db:"role" json:"role"`
	Balance         int64     `db:"balance" json:"balance"`
	ReservedBalance int64     `db:"reserved_balance" json:"reserved_balance"`
	IsBlocked       bool      `db:"is_blocked" json:"is_blocked"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}
