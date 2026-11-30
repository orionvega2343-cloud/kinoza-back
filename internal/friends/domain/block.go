package domain

import "time"

type Block struct {
	ID        int       `db:"id"`
	UserIDA   string    `db:"user_id_a"`
	UserIDB   string    `db:"user_id_b"`
	CreatedAt time.Time `db:"created_at"`
}

func NewBlock(user1, user2 string) *Block {
	if user1 > user2 {
		user1, user2 = user2, user1
	}
	return &Block{UserIDA: user1, UserIDB: user2}
}

func (b *Block) BlockedOf(userID string) string {
	if b.UserIDA == userID {
		return b.UserIDB
	}
	return b.UserIDA
}
