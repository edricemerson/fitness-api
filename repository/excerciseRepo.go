package repository

import (
	"database/sql"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/entity"
)

type ExerciseRepository struct {
	db *sql.DB
}

func NewExerciseRepository(db *sql.DB) *ExerciseRepository {
	return &ExerciseRepository{db: db}
}

func (r *ExerciseRepository) Create(workoutID int, name, description string) (*entity.Exercise, error) {

	var e entity.Exercise

	err := r.db.QueryRow(`
		INSERT INTO exercises (workout_id, name, description)
		VALUES ($1,$2,$3)
		RETURNING id, workout_id, name, description, created_at
	`, workoutID, name, description).Scan(
		&e.ID,
		&e.WorkoutID,
		&e.Name,
		&e.Description,
		&e.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &e, nil
}

func (r *WorkoutRepository) IsOwner(workoutID, userID int) (bool, error) {

	var exists bool

	err := r.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM workouts WHERE id=$1 AND user_id=$2
		)
	`, workoutID, userID).Scan(&exists)

	return exists, err
}

func (r *ExerciseRepository) Delete(userID, id int) (*entity.Exercise, error) {

	var e entity.Exercise

	err := r.db.QueryRow(`
		DELETE FROM exercises e
		USING workouts w
		WHERE e.id=$1
		AND e.workout_id=w.id
		AND w.user_id=$2
		RETURNING e.id, e.workout_id, e.name, e.description, e.created_at
	`, id, userID).Scan(
		&e.ID,
		&e.WorkoutID,
		&e.Name,
		&e.Description,
		&e.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &e, nil
}
