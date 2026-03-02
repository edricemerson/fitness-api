package entity

import "time"

type Log struct {
	ID         int       `json:"id"`
	ExerciseID int       `json:"exercise_id"`
	UserID     int       `json:"-"`
	SetCount   int       `json:"set_count"`
	RepCount   int       `json:"rep_count"`
	Weight     int       `json:"weight"`
	CreatedAt  time.Time `json:"created_at"`
}
