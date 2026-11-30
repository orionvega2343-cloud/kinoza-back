package repository

import (
	"context"
	"fmt"

	"kinoza-back/internal/friends/domain"
	"kinoza-back/pkg/querier"
)

type blockRepo struct {
	db querier.Querier
}

func NewBlockRepository(db querier.Querier) domain.BlockRepository {
	return &blockRepo{db: db}
}

var _ domain.BlockRepository = (*blockRepo)(nil)

func (r *blockRepo) Create(ctx context.Context, b *domain.Block) error {
	query := `
	INSERT INTO blocks (user_id_a, user_id_b)
	VALUES($1, $2)
	RETURNING id, created_at
	`
	err := querier.GetQuerier(ctx, r.db).GetContext(ctx, b, query, b.UserIDA, b.UserIDB)
	if err != nil {
		return fmt.Errorf("block repo create: %w", err)
	}
	return nil
}

func (r *blockRepo) Exists(ctx context.Context, b *domain.Block) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM blocks WHERE user_id_a = $1 AND user_id_b = $2)`

	var exists bool
	err := querier.GetQuerier(ctx, r.db).GetContext(ctx, &exists, query, b.UserIDA, b.UserIDB)
	if err != nil {
		return false, fmt.Errorf("block repo exists: %w", err)
	}
	return exists, nil
}

func (r *blockRepo) Delete(ctx context.Context, b *domain.Block) error {
	query := `DELETE FROM blocks WHERE user_id_a = $1 AND user_id_b = $2`

	result, err := querier.GetQuerier(ctx, r.db).ExecContext(ctx, query, b.UserIDA, b.UserIDB)
	if err != nil {
		return fmt.Errorf("block repo delete: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("blocks delete: %w", err)
	}

	if rows == 0 {
		return domain.ErrBlockNotFound
	}
	return nil
}

func (r *blockRepo) List(ctx context.Context, userID string) ([]domain.Block, error) {
	query := `
	SELECT id, user_id_a, user_id_b, created_at
	FROM blocks
	WHERE user_id_a = $1 OR user_id_b = $1
	ORDER BY created_at DESC
	`
	blocks := []domain.Block{}
	err := querier.GetQuerier(ctx, r.db).SelectContext(ctx, &blocks, query, userID)
	if err != nil {
		return nil, fmt.Errorf("block repo list: %w", err)
	}
	return blocks, nil
}
