package handler

import (
	"kinoza-back/internal/friends/domain"
	"kinoza-back/internal/friends/dto"
)

func toFriendRequestResponse(r *domain.FriendRequest) dto.FriendRequestResponse {
	return dto.FriendRequestResponse{
		ID:         r.ID,
		FromUserID: r.FromUserID,
		ToUserID:   r.ToUserID,
		Status:     r.Status,
		CreatedAt:  r.CreatedAt,
	}
}

func toFriendRequestListResponse(requests []domain.FriendRequest) []dto.FriendRequestResponse {
	res := make([]dto.FriendRequestResponse, 0, len(requests))

	for _, r := range requests {
		res = append(res, toFriendRequestResponse(&r))
	}
	return res
}

func toFriendListResponse(friendships []domain.Friendship, userID string) []dto.FriendResponse {
	res := make([]dto.FriendResponse, 0, len(friendships))

	for _, f := range friendships {
		res = append(res, dto.FriendResponse{
			ID:        f.ID,
			FriendID:  f.FriendOf(userID),
			CreatedAt: f.CreatedAt,
		})
	}
	return res
}

func toBlockResponse(b *domain.Block, userID string) dto.BlockResponse {
	return dto.BlockResponse{
		ID:            b.ID,
		BlockedUserID: b.BlockedOf(userID),
		CreatedAt:     b.CreatedAt,
	}
}

func toBlockListResponse(blocks []domain.Block, userID string) []dto.BlockResponse {
	res := make([]dto.BlockResponse, 0, len(blocks))

	for _, b := range blocks {
		res = append(res, toBlockResponse(&b, userID))
	}
	return res
}
