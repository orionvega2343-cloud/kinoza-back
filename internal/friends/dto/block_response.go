package dto

import "time"

type BlockResponse struct {
	ID            int       `json:"id"`
	BlockedUserID string    `json:"blocked_user_id"`
	CreatedAt     time.Time `json:"created_at"`
}
