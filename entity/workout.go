package entity

import "time"

type Workout struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	UserID      int       `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
}
