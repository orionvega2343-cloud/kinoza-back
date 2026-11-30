package service

import (
	"context"
	"testing"

	"kinoza-back/internal/friends/domain"
	"kinoza-back/internal/friends/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestBlockService_Block(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		blocked   string
		exists    bool
		existsErr error
		createErr error
		wantErr   error
	}{
		{name: "success", userID: "u1", blocked: "u2", wantErr: nil},
		{name: "block self", userID: "u1", blocked: "u1", wantErr: domain.ErrBlockSelf},
		{name: "already exists", userID: "u1", blocked: "u2", exists: true, wantErr: domain.ErrBlockAlreadyExists},
		{name: "exists error", userID: "u1", blocked: "u2", existsErr: domain.ErrDB, wantErr: domain.ErrDB},
		{name: "create error", userID: "u1", blocked: "u2", createErr: domain.ErrDB, wantErr: domain.ErrDB},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(mocks.BlockRepositoryMock)
			if tt.userID != tt.blocked {
				repo.On("Exists", mock.Anything, mock.Anything).Return(tt.exists, tt.existsErr)
				if !tt.exists && tt.existsErr == nil {
					repo.On("Create", mock.Anything, mock.Anything).Return(tt.createErr)
				}
			}
			svc := NewBlockService(repo)

			err := svc.Block(context.Background(), tt.userID, tt.blocked)

			assert.ErrorIs(t, err, tt.wantErr)
			repo.AssertExpectations(t)
		})
	}
}

func TestBlockService_Unblock(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{name: "success", wantErr: nil},
		{name: "not found", repoErr: domain.ErrBlockNotFound, wantErr: domain.ErrBlockNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(mocks.BlockRepositoryMock)
			repo.On("Delete", mock.Anything, mock.Anything).Return(tt.repoErr)
			svc := NewBlockService(repo)

			err := svc.Unblock(context.Background(), "u1", "u2")

			assert.ErrorIs(t, err, tt.wantErr)
			repo.AssertExpectations(t)
		})
	}
}

func TestBlockService_List(t *testing.T) {
	blocks := []domain.Block{{ID: 1, UserIDA: "u1", UserIDB: "u2"}}

	tests := []struct {
		name      string
		repoItems []domain.Block
		repoErr   error
		wantItems []domain.Block
		wantErr   error
	}{
		{name: "success", repoItems: blocks, wantItems: blocks, wantErr: nil},
		{name: "repo error", repoErr: domain.ErrDB, wantErr: domain.ErrDB},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(mocks.BlockRepositoryMock)
			repo.On("List", mock.Anything, "u1").Return(tt.repoItems, tt.repoErr)
			svc := NewBlockService(repo)

			got, err := svc.List(context.Background(), "u1")

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantItems, got)
			repo.AssertExpectations(t)
		})
	}
}
