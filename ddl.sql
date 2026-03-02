-- USERS
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE,
    email VARCHAR(150) NOT NULL UNIQUE,
    full_name VARCHAR(150) NOT NULL,
    password VARCHAR(255) NOT NULL,
    weight INTEGER NOT NULL,
    height INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- WORKOUTS
CREATE TABLE workouts (
    id SERIAL PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    description TEXT NOT NULL,
    user_id INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_workout_user
        FOREIGN KEY(user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

-- EXERCISES
CREATE TABLE exercises (
    id SERIAL PRIMARY KEY,
    workout_id INTEGER NOT NULL,
    name VARCHAR(150) NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_exercise_workout
        FOREIGN KEY(workout_id)
        REFERENCES workouts(id)
        ON DELETE CASCADE
);

-- EXERCISE LOGS
CREATE TABLE exercise_logs (
    id SERIAL PRIMARY KEY,
    exercise_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    set_count INTEGER NOT NULL,
    rep_count INTEGER NOT NULL,
    weight INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_log_exercise
        FOREIGN KEY(exercise_id)
        REFERENCES exercises(id)
        ON DELETE CASCADE,
    CONSTRAINT fk_log_user
        FOREIGN KEY(user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

INSERT INTO users (username, full_name, email, password, weight, height)
VALUES
('edric', 'Edric Emerson', 'edric@email.com', '$2a$10$hashedpassword1', 70, 175),
('andrew', 'Andrew Wijaya', 'andrew@email.com', '$2a$10$hashedpassword2', 80, 180),
('michael', 'Michael Tan', 'michael@email.com', '$2a$10$hashedpassword3', 68, 172),
('kevin', 'Kevin Hartono', 'kevin@email.com', '$2a$10$hashedpassword4', 75, 178),
('bryan', 'Bryan Saputra', 'bryan@email.com', '$2a$10$hashedpassword5', 82, 185);

INSERT INTO workouts (name, description, user_id)
VALUES
('Chest Day', 'Chest focused workout', 1),
('Leg Day', 'Leg strength training', 2),
('Back Day', 'Back muscle training', 3),
('Shoulder Day', 'Shoulder hypertrophy workout', 4),
('Full Body', 'Complete body workout', 5);

INSERT INTO exercises (workout_id, name, description)
VALUES
(1, 'Bench Press', 'Flat barbell bench press'),
(2, 'Squat', 'Barbell back squat'),
(3, 'Deadlift', 'Conventional deadlift'),
(4, 'Overhead Press', 'Standing shoulder press'),
(5, 'Burpees', 'Full body cardio exercise');

INSERT INTO exercise_logs (exercise_id, user_id, set_count, rep_count, weight)
VALUES
(1, 1, 4, 12, 60),
(2, 2, 5, 10, 100),
(3, 3, 4, 8, 120),
(4, 4, 3, 12, 40),
(5, 5, 4, 15, 0);