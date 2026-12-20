package main

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	r := newRouter(nil)
	request(t, r, "GET", "/health", "", "", 200)
	request(t, r, "GET", "/unknown", "", "", 404)
	request(t, r, "PATCH", "/api/v1/tasks/1", "", "", 405)
	request(t, r, "GET", "/api/v1/tasks/0", "", "", 400)
}
func TestCRUDPostgres(t *testing.T) {
	dsn := os.Getenv("TASKS_TEST_DSN")
	if dsn == "" {
		t.Skip("set TASKS_TEST_DSN to a separate test database")
	}
	db, err := openDB(dsn)
	if err != nil {
		t.Fatal("test database connection failed")
	}
	pool, _ := db.DB()
	defer pool.Close()
	var dbName string
	if err := db.Raw("SELECT current_database()").Scan(&dbName).Error; err != nil || dbName != "tasks_lab_test" {
		t.Fatal("test database must be named tasks_lab_test")
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	p := Project{Name: fmt.Sprintf("api-test-%d", time.Now().UnixNano())}
	if err := tx.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	r := newRouter(tx)
	const base = "/api/v1/tasks"
	const media = "application/json"
	request(t, r, "GET", "/api/v1/projects", "", "", 200)
	filter := fmt.Sprintf("?project_id=%d", p.ID)
	if w := request(t, r, "GET", base+filter, "", "", 200); w.Body.String() != "[]" {
		t.Fatal(w.Body.String())
	}
	body := fmt.Sprintf(`{"project_id":%d,"title":"  API task  ","priority":2}`, p.ID)
	w := request(t, r, "POST", base, body, media, 201)
	var task Task
	if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil || task.ID <= 0 || task.Project.ID != p.ID || task.Status != "new" || task.Title != "API task" || task.Priority != 2 {
		t.Fatal(w.Body.String())
	}
	path := fmt.Sprintf("%s/%d", base, task.ID)
	request(t, r, "GET", path, "", "", 200)
	request(t, r, "GET", base+filter+"&status=new", "", "", 200)
	request(t, r, "GET", base+"?project_id=0", "", "", 400)
	request(t, r, "GET", base+"?status=bad", "", "", 400)
	request(t, r, "POST", base, `{"project_id":9223372036854775807,"title":"x","priority":1}`, media, 404)
	request(t, r, "POST", base, `{}`, media, 400)
	request(t, r, "PUT", path, `{"title":"x","status":"bad","priority":2}`, media, 400)
	w = request(t, r, "PUT", path, `{"title":"Updated","status":"done","priority":3}`, media, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil || task.Status != "done" || task.Title != "Updated" || task.Priority != 3 || task.ProjectID != p.ID {
		t.Fatal(w.Body.String())
	}
	var saved Task
	if err := tx.First(&saved, task.ID).Error; err != nil || saved.Status != "done" {
		t.Fatal("database not updated")
	}
	if w := request(t, r, "GET", base+filter+"&status=new", "", "", 200); w.Body.String() != "[]" {
		t.Fatal(w.Body.String())
	}
	if w := request(t, r, "DELETE", path, "", "", 204); w.Body.Len() != 0 {
		t.Fatal("204 must have no body")
	}
	request(t, r, "GET", path, "", "", 404)
	request(t, r, "PUT", path, `{"title":"x","status":"done","priority":1}`, media, 404)
	request(t, r, "DELETE", path, "", "", 404)
}
