package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Обработка ошибок базы данных
func dbError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		fail(c, 404, "record not found")

	case errors.Is(err, gorm.ErrForeignKeyViolated):
		fail(c, 409, "related record unavailable")

	default:
		log.Print("database operation failed")
		fail(c, 500, "internal server error")
	}
}

// Регистрация маршрутов
func newRouter(db *gorm.DB) *gin.Engine {
	r := baseRouter()

	api := r.Group("/api/v1")

	api.GET("/projects", listProjects(db))
	api.GET("/tasks", listTasks(db))
	api.GET("/tasks/:id", getTask(db))
	api.POST("/tasks", createTask(db))
	api.PUT("/tasks/:id", updateTask(db))
	api.DELETE("/tasks/:id", deleteTask(db))

	return r
}

// Получение проектов
func listProjects(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		projects := make([]Project, 0)

		err := db.WithContext(c.Request.Context()).
			Order("id ASC").
			Find(&projects).Error

		if err != nil {
			dbError(c, err)
			return
		}

		c.JSON(http.StatusOK, projects)
	}
}

// Получение задач с фильтрацией
func listTasks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")

		if status != "" && !validStatus(status) {
			fail(c, 400, "invalid status")
			return
		}

		var projectID int64

		if rawID, exists := c.GetQuery("project_id"); exists {
			id, valid := positiveID(rawID)

			if !valid {
				fail(c, 400, "invalid project_id")
				return
			}

			projectID = id
		}

		query := db.WithContext(c.Request.Context()).
			Preload("Project").
			Order("id ASC")

		if status != "" {
			query = query.Where("status = ?", status)
		}

		if projectID != 0 {
			query = query.Where("project_id = ?", projectID)
		}

		tasks := make([]Task, 0)

		if err := query.Find(&tasks).Error; err != nil {
			dbError(c, err)
			return
		}

		c.JSON(http.StatusOK, tasks)
	}
}

// Получение задачи по ID
func getTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, valid := positiveID(c.Param("id"))

		if !valid {
			fail(c, 400, "invalid id")
			return
		}

		var task Task

		err := db.WithContext(c.Request.Context()).
			Preload("Project").
			First(&task, id).Error

		if err != nil {
			dbError(c, err)
			return
		}

		c.JSON(http.StatusOK, task)
	}
}

// Создание задачи
func createTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input createRequest

		if !readJSON(c, &input) {
			return
		}

		title := cleanTitle(input.Title)

		if title == "" {
			fail(c, 400, "invalid title")
			return
		}

		task := Task{
			ProjectID: input.ProjectID,
			Title:     title,
			Status:    "new",
			Priority:  input.Priority,
		}

		err := db.WithContext(c.Request.Context()).
			Transaction(func(tx *gorm.DB) error {

				if err := tx.First(
					&task.Project,
					input.ProjectID,
				).Error; err != nil {
					return err
				}

				return tx.Omit("Project").
					Create(&task).Error
			})

		if err != nil {
			dbError(c, err)
			return
		}

		c.JSON(http.StatusCreated, task)
	}
}

// Изменение задачи
func updateTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, valid := positiveID(c.Param("id"))

		if !valid {
			fail(c, 400, "invalid id")
			return
		}

		var input updateRequest

		if !readJSON(c, &input) {
			return
		}

		title := cleanTitle(input.Title)

		if title == "" {
			fail(c, 400, "invalid title")
			return
		}

		var task Task

		err := db.WithContext(c.Request.Context()).
			Transaction(func(tx *gorm.DB) error {

				result := tx.Model(&Task{}).
					Where("id = ?", id).
					Updates(map[string]any{
						"title":    title,
						"status":   input.Status,
						"priority": input.Priority,
					})

				if result.Error != nil {
					return result.Error
				}

				if result.RowsAffected == 0 {
					return gorm.ErrRecordNotFound
				}

				return tx.Preload("Project").
					First(&task, id).Error
			})

		if err != nil {
			dbError(c, err)
			return
		}

		c.JSON(http.StatusOK, task)
	}
}

// Удаление задачи
func deleteTask(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, valid := positiveID(c.Param("id"))

		if !valid {
			fail(c, 400, "invalid id")
			return
		}

		result := db.WithContext(c.Request.Context()).
			Delete(&Task{}, id)

		if result.Error != nil {
			dbError(c, result.Error)
			return
		}

		if result.RowsAffected == 0 {
			dbError(c, gorm.ErrRecordNotFound)
			return
		}

		c.Status(http.StatusNoContent)
	}
}
