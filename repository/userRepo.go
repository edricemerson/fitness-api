package repository

import (
	"database/sql"
	"ftgo-rmt-014-p2-graded-challenge-3-Template-P2-V2-Graded-Challenge-3-main/entity"
)

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) Create(user entity.User) (int, error) {

	query := `
	INSERT INTO users (username, full_name, email, password, weight, height)
	VALUES ($1,$2,$3,$4,$5,$6)
	RETURNING id
	`

	var id int
	err := r.DB.QueryRow(
		query,
		user.Username,
		user.FullName,
		user.Email,
		user.Password,
		user.Weight,
		user.Height,
	).Scan(&id)

	return id, err
}

func (r *UserRepository) FindByEmail(email string) (entity.User, error) {

	query := `
	SELECT id, username, full_name, email, password, weight, height
	FROM users
	WHERE email=$1
	`

	var user entity.User

	err := r.DB.QueryRow(query, email).Scan(
		&user.ID,
		&user.Username,
		&user.FullName,
		&user.Email,
		&user.Password,
		&user.Weight,
		&user.Height,
	)

	return user, err
}

func (r *UserRepository) FindByID(id int) (entity.User, error) {

	query := `
	SELECT id, username, full_name, email, weight, height
	FROM users
	WHERE id=$1
	`

	var user entity.User

	err := r.DB.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.FullName,
		&user.Email,
		&user.Weight,
		&user.Height,
	)

	return user, err
}
