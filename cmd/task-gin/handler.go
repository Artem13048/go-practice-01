package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type createRequest struct {
	Title    string `json:"title" binding:"required"`
	Priority int    `json:"priority" binding:"required,min=1,max=3"`
}

// Регистрация маршрутов
func newRouter(store *Store) *gin.Engine {
	r := baseRouter()

	api := r.Group("/api/v1")

	api.GET("/tasks", listTasks(store))
	api.GET("/tasks/:id", getTask(store))
	api.POST("/tasks", createTask(store))

	return r
}

// Получение списка задач
func listTasks(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")

		if status != "" && !validStatus(status) {
			fail(c, http.StatusBadRequest, "invalid status")
			return
		}

		tasks := store.list(status)

		c.JSON(http.StatusOK, tasks)
	}
}

// Получение задачи по ID
func getTask(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, valid := positiveID(c.Param("id"))

		if !valid {
			fail(c, http.StatusBadRequest, "invalid id")
			return
		}

		task, found := store.get(id)

		if !found {
			fail(c, http.StatusNotFound, "task not found")
			return
		}

		c.JSON(http.StatusOK, task)
	}
}

// Создание новой задачи
func createTask(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input createRequest

		if !readJSON(c, &input) {
			return
		}

		title := cleanTitle(input.Title)

		if title == "" {
			fail(c, http.StatusBadRequest, "invalid title")
			return
		}

		task := store.add(title, input.Priority)

		c.JSON(http.StatusCreated, task)
	}
}
