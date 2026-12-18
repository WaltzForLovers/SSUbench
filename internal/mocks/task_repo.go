package mocks

import (
	"context"

	"github.com/FelixWinchester/ssubench/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type TaskRepo struct {
	mock.Mock
}

func (m *TaskRepo) Create(ctx context.Context, task *domain.Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *TaskRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Task), args.Error(1)
}

func (m *TaskRepo) List(ctx context.Context, viewerID uuid.UUID, status string, limit, offset int) ([]*domain.Task, error) {
	args := m.Called(ctx, viewerID, status, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Task), args.Error(1)
}

func (m *TaskRepo) ListByUser(ctx context.Context, viewerID uuid.UUID, view string, limit, offset int) ([]*domain.Task, error) {
	args := m.Called(ctx, viewerID, view, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Task), args.Error(1)
}

func (m *TaskRepo) CountByUser(ctx context.Context, viewerID uuid.UUID) (map[string]int64, error) {
	args := m.Called(ctx, viewerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]int64), args.Error(1)
}

func (m *TaskRepo) UpdateDraft(ctx context.Context, taskID, customerID uuid.UUID, title, description string, reward int64) (bool, error) {
	args := m.Called(ctx, taskID, customerID, title, description, reward)
	return args.Bool(0), args.Error(1)
}

func (m *TaskRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *TaskRepo) SubmitWork(ctx context.Context, id uuid.UUID, note, url string) error {
	args := m.Called(ctx, id, note, url)
	return args.Error(0)
}

func (m *TaskRepo) AssignExecutor(ctx context.Context, taskID, executorID uuid.UUID) error {
	args := m.Called(ctx, taskID, executorID)
	return args.Error(0)
}
