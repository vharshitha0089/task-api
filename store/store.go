package store

import (
	"strconv"

	"github.com/vharshitha0089/task-api/models"
)

var NextID = 1

func GetAll() []models.Task {
	rows, err := DB.Query("SELECT * FROM tasks")
	if err != nil {
		return nil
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

	return tasks
}

func GetByID(id string) (*models.Task, bool) {
	var task models.Task

	err := DB.QueryRow(
		"SELECT * FROM tasks WHERE id = ?",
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

func Add(task models.Task) models.Task {
	task.ID = strconv.Itoa(NextID)
	NextID++

	_, err := DB.Exec(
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
		return models.Task{}
	}

	return task
}

func Update(id string, updated models.Task) (*models.Task, bool) {

	_, found := GetByID(id)
	if !found {
		return nil, false
	}

	_, err := DB.Exec(
		`UPDATE tasks
		SET title = ?, description = ?, status = ?, updated_at = ?
		WHERE id = ?`,
		updated.Title,
		updated.Description,
		updated.Status,
		updated.UpdatedAt,
		id,
	)

	if err != nil {
		return nil, false
	}

	return GetByID(id)
}

func Delete(id string) bool {
	result, err := DB.Exec(
		"DELETE FROM tasks WHERE id = ?",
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
