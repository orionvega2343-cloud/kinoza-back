package mocks

import (
	"context"

	"kinoza-back/internal/friends/domain"

	"github.com/stretchr/testify/mock"
)

type BlockServiceMock struct {
	mock.Mock
}

func (m *BlockServiceMock) Block(ctx context.Context, userID, blockedUserID string) error {
	args := m.Called(ctx, userID, blockedUserID)
	return args.Error(0)
}

func (m *BlockServiceMock) Unblock(ctx context.Context, userID, blockedUserID string) error {
	args := m.Called(ctx, userID, blockedUserID)
	return args.Error(0)
}

func (m *BlockServiceMock) List(ctx context.Context, userID string) ([]domain.Block, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Block), args.Error(1)
}

type BlockRepositoryMock struct {
	mock.Mock
}

func (m *BlockRepositoryMock) Create(ctx context.Context, b *domain.Block) error {
	args := m.Called(ctx, b)
	return args.Error(0)
}

func (m *BlockRepositoryMock) Exists(ctx context.Context, b *domain.Block) (bool, error) {
	args := m.Called(ctx, b)
	return args.Bool(0), args.Error(1)
}

func (m *BlockRepositoryMock) Delete(ctx context.Context, b *domain.Block) error {
	args := m.Called(ctx, b)
	return args.Error(0)
}

func (m *BlockRepositoryMock) List(ctx context.Context, userID string) ([]domain.Block, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Block), args.Error(1)
}

type FriendshipServiceMock struct {
	mock.Mock
}

func (m *FriendshipServiceMock) List(ctx context.Context, userID string) ([]domain.Friendship, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]domain.Friendship), args.Error(1)
}

func (m *FriendshipServiceMock) Delete(ctx context.Context, userID, friendID string) error {
	args := m.Called(ctx, userID, friendID)
	return args.Error(0)
}
