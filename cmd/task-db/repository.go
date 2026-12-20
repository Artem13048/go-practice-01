package main

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// Получение всех проектов
func listProjects(ctx context.Context, db *gorm.DB) ([]Project, error) {
	var projects []Project

	err := db.WithContext(ctx).
		Order("id ASC").
		Find(&projects).Error

	return projects, err
}

// Получение всех задач
func listTasks(ctx context.Context, db *gorm.DB) ([]Task, error) {
	var tasks []Task

	err := db.WithContext(ctx).
		Preload("Project").
		Order("id ASC").
		Find(&tasks).Error

	return tasks, err
}

// Получение задач определённого проекта
func listProjectTasks(ctx context.Context, db *gorm.DB, id int64) ([]Task, error) {
	var tasks []Task

	err := db.WithContext(ctx).
		Where("project_id = ?", id).
		Preload("Project").
		Order("id ASC").
		Find(&tasks).Error

	return tasks, err
}

// Получение задачи по ID
func getTask(ctx context.Context, db *gorm.DB, id int64) (Task, error) {
	var task Task

	err := db.WithContext(ctx).
		Where("id = ?", id).
		Preload("Project").
		First(&task).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Task{}, fmt.Errorf("задача %d не найдена: %w", id, err)
	}

	if err != nil {
		return Task{}, err
	}

	return task, nil
}

// Создание новой задачи
func createTask(
	ctx context.Context,
	db *gorm.DB,
	projectID int64,
	title string,
	priority int16,
) (Task, error) {

	cleanTitle, err := validateNewTask(title, priority)

	if err != nil {
		return Task{}, err
	}

	var project Project

	err = db.WithContext(ctx).
		First(&project, projectID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Task{}, fmt.Errorf("проект %d не найден: %w", projectID, err)
	}

	if err != nil {
		return Task{}, err
	}

	task := Task{
		ProjectID: projectID,
		Title:     cleanTitle,
		Status:    "new",
		Priority:  priority,
	}

	err = db.WithContext(ctx).Create(&task).Error

	if err != nil {
		return Task{}, err
	}

	task.Project = project

	return task, nil
}

// Завершение задачи
func completeTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).
		Model(&Task{}).
		Where("id = ?", id).
		Update("status", "done")

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("задача %d не найдена", id)
	}

	return nil
}

// Удаление задачи
func deleteTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&Task{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("задача %d не найдена", id)
	}

	return nil
}
