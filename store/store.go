package store

import (
	"strconv"

	"github.com/vharshitha0089/task-api/models"
)

var Tasks []models.Task
var NextID = 1

func GetAll() []models.Task {
	return Tasks
}

func GetByID(id string) (*models.Task, bool) {
	for i := range Tasks {
		if Tasks[i].ID == id {
			return &Tasks[i], true
		}
	}
	return nil, false
}

func Add(task models.Task) models.Task {
	task.ID = strconv.Itoa(NextID)
	NextID++

	Tasks = append(Tasks, task)
	return task

}

func Update(id string, updated models.Task) (*models.Task, bool) {
	for i := range Tasks {
		if Tasks[i].ID == id {

			if updated.Title != "" {
				Tasks[i].Title = updated.Title
			}

			if updated.Description != "" {
				Tasks[i].Description = updated.Description
			}

			if updated.Status != "" {
				Tasks[i].Status = updated.Status
			}

			return &Tasks[i], true
		}
	}

	return nil, false

}

func Delete(id string) bool {
	for i := range Tasks {
		if Tasks[i].ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}

	return false

}
