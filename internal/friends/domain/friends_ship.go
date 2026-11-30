package domain

import "time"

type Friendship struct {
	ID        int       `db:"id"`
	UserIDA   string    `db:"user_id_a"`
	UserIDB   string    `db:"user_id_b"`
	CreatedAt time.Time `db:"created_at"`
}

func NewFriendship(user1, user2 string) *Friendship {
	if user1 > user2 {
		user1, user2 = user2, user1
	}
	return &Friendship{UserIDA: user1, UserIDB: user2}
}

func (f *Friendship) FriendOf(userID string) string {
	if f.UserIDA == userID {
		return f.UserIDB
	}
	return f.UserIDA
}
