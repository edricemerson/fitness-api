package entity

import "time"

type Exercise struct {
	ID          int       `json:"id"`
	WorkoutID   int       `json:"workout_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
