package dto

type BlockRequest struct {
	BlockedUserID string `json:"blocked_user_id" binding:"required,uuid"`
}
