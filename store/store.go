package store

import (
	"database/sql"
	"fmt"
	"strconv"

	"github.com/vharshitha0089/task-api/models"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{
		db: db,
	}
}

var NextID = 1

func (s *Store) GetAll() []models.Task {
	rows, err := s.db.Query(
		"SELECT id, title, description, status, created_at, updated_at FROM tasks",
	)
	if err != nil {
		return []models.Task{}
	}
	defer rows.Close()

	var tasks []models.Task

	for rows.Next() {
		var task models.Task

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.CreatedAt,
			&task.UpdatedAt,
		)

		if err != nil {
			continue
		}

		tasks = append(tasks, task)
	}

	if tasks == nil {
		return []models.Task{}
	}

	return tasks
}

func (s *Store) GetByID(id string) (*models.Task, bool) {
	var task models.Task

	err := s.db.QueryRow(
		"SELECT id, title, description, status, created_at, updated_at FROM tasks WHERE id=?",
		id,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		return nil, false
	}

	return &task, true
}
func (s *Store) Add(task models.Task) models.Task {
	task.ID = strconv.Itoa(NextID)
	NextID++

	fmt.Println("Task before insert:", task)

	_, err := s.db.Exec(
		`INSERT INTO tasks
		(id, title, description, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		task.ID,
		task.Title,
		task.Description,
		task.Status,
		task.CreatedAt,
		task.UpdatedAt,
	)

	if err != nil {
		fmt.Println("INSERT ERROR:", err)
		return models.Task{}
	}

	fmt.Println("Insert successful")

	return task
}
func (s *Store) Update(id string, updated models.Task) (*models.Task, bool) {
	existing, found := s.GetByID(id)
	if !found {
		return nil, false
	}

	if updated.Title != "" {
		existing.Title = updated.Title
	}

	if updated.Description != "" {
		existing.Description = updated.Description
	}

	if updated.Status != "" {
		existing.Status = updated.Status
	}

	existing.UpdatedAt = updated.UpdatedAt

	_, err := s.db.Exec(
		`UPDATE tasks
		SET title=?, description=?, status=?, updated_at=?
		WHERE id=?`,
		existing.Title,
		existing.Description,
		existing.Status,
		existing.UpdatedAt,
		id,
	)

	if err != nil {
		return nil, false
	}

	return existing, true
}

func (s *Store) Delete(id string) bool {
	result, err := s.db.Exec(
		"DELETE FROM tasks WHERE id=?",
		id,
	)

	if err != nil {
		return false
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false
	}

	return rowsAffected > 0
}
