package service

import (
	"context"

	"kinoza-back/internal/friends/domain"
)

type BlockService struct {
	repo domain.BlockRepository
}

func NewBlockService(repo domain.BlockRepository) *BlockService {
	return &BlockService{
		repo: repo,
	}
}

var _ domain.BlockService = (*BlockService)(nil)

func (s *BlockService) Block(ctx context.Context, userID, blockedUserID string) error {
	if userID == blockedUserID {
		return domain.ErrBlockSelf
	}
	b := domain.NewBlock(userID, blockedUserID)
	exists, err := s.repo.Exists(ctx, b)
	if err != nil {
		return err
	}
	if exists {
		return domain.ErrBlockAlreadyExists
	}
	return s.repo.Create(ctx, b)
}

func (s *BlockService) Unblock(ctx context.Context, userID, blockedUserID string) error {
	return s.repo.Delete(ctx, domain.NewBlock(userID, blockedUserID))
}

func (s *BlockService) List(ctx context.Context, userID string) ([]domain.Block, error) {
	return s.repo.List(ctx, userID)
}
