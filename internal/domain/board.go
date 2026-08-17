package domain

import "time"

type Board struct {
	ID        int64     `json:"id"`
	OwnerID   int64     `json:"owner_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type BoardDetail struct {
	Board
	Lists []*ListWithCards `json:"lists"`
}
