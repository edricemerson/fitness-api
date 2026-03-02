package repository

import (
	"database/sql"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/entity"
)

type WorkoutRepository struct {
	db *sql.DB
}

func NewWorkoutRepository(db *sql.DB) *WorkoutRepository {
	return &WorkoutRepository{
		db: db,
	}
}

func (r *WorkoutRepository) GetAllByUserID(userID int) ([]entity.Workout, error) {
	rows, err := r.db.Query(`
		SELECT id, name, description, user_id, created_at
		FROM workouts
		WHERE user_id=$1
	`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workouts []entity.Workout

	for rows.Next() {
		var w entity.Workout
		err := rows.Scan(&w.ID, &w.Name, &w.Description, &w.UserID, &w.CreatedAt)
		if err != nil {
			return nil, err
		}
		workouts = append(workouts, w)
	}

	return workouts, nil
}

func (r *WorkoutRepository) GetByID(userID, workoutID int) (*entity.Workout, error) {

	var w entity.Workout

	err := r.db.QueryRow(`
		SELECT id, name, description, user_id, created_at
		FROM workouts
		WHERE id=$1 AND user_id=$2
	`, workoutID, userID).Scan(
		&w.ID,
		&w.Name,
		&w.Description,
		&w.UserID,
		&w.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &w, nil
}

func (r *WorkoutRepository) Create(userID int, name, description string) (*entity.Workout, error) {

	var w entity.Workout

	err := r.db.QueryRow(`
		INSERT INTO workouts (name, description, user_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, description, user_id, created_at
	`, name, description, userID).Scan(
		&w.ID,
		&w.Name,
		&w.Description,
		&w.UserID,
		&w.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &w, nil
}

func (r *WorkoutRepository) Update(userID, id int, name, description string) (*entity.Workout, error) {

	var w entity.Workout

	err := r.db.QueryRow(`
		UPDATE workouts
		SET name=$1, description=$2
		WHERE id=$3 AND user_id=$4
		RETURNING id, name, description, user_id, created_at
	`, name, description, id, userID).Scan(
		&w.ID,
		&w.Name,
		&w.Description,
		&w.UserID,
		&w.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &w, nil
}

func (r *WorkoutRepository) Delete(userID, id int) (*entity.Workout, error) {

	var w entity.Workout

	err := r.db.QueryRow(`
		DELETE FROM workouts
		WHERE id=$1 AND user_id=$2
		RETURNING id, name, description, user_id, created_at
	`, id, userID).Scan(
		&w.ID,
		&w.Name,
		&w.Description,
		&w.UserID,
		&w.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &w, nil
}
