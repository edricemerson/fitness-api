package repository

import (
	"database/sql"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/entity"
)

type LogRepository struct {
	db *sql.DB
}

func NewLogRepository(db *sql.DB) *LogRepository {
	return &LogRepository{db: db}
}

func (r *LogRepository) IsExerciseOwner(exerciseID, userID int) (bool, error) {

	var exists bool

	err := r.db.QueryRow(`
		SELECT EXISTS(
			SELECT 1
			FROM exercises e
			JOIN workouts w ON e.workout_id = w.id
			WHERE e.id=$1 AND w.user_id=$2
		)
	`, exerciseID, userID).Scan(&exists)

	return exists, err
}

func (r *LogRepository) Create(log entity.Log) (*entity.Log, error) {

	err := r.db.QueryRow(`
		INSERT INTO exercise_logs (exercise_id, user_id, set_count, rep_count, weight)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, exercise_id, user_id, set_count, rep_count, weight, created_at
	`,
		log.ExerciseID,
		log.UserID,
		log.SetCount,
		log.RepCount,
		log.Weight,
	).Scan(
		&log.ID,
		&log.ExerciseID,
		&log.UserID,
		&log.SetCount,
		&log.RepCount,
		&log.Weight,
		&log.CreatedAt,
	)

	return &log, err
}

func (r *LogRepository) GetAll(userID int) ([]entity.Log, error) {

	rows, err := r.db.Query(`
		SELECT id, exercise_id, user_id, set_count, rep_count, weight, created_at
		FROM exercise_logs
		WHERE user_id=$1
	`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []entity.Log

	for rows.Next() {
		var l entity.Log
		rows.Scan(&l.ID, &l.ExerciseID, &l.UserID, &l.SetCount, &l.RepCount, &l.Weight, &l.CreatedAt)
		logs = append(logs, l)
	}

	return logs, nil
}
