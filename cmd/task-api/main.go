package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, err
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(10)
	pool.SetMaxIdleConns(5)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, err
	}
	return db, nil
}
func main() {
	dsn := os.Getenv("TASKS_DSN")
	if dsn == "" {
		log.Fatal("set TASKS_DSN")
	}
	db, err := openDB(dsn)
	if err != nil {
		log.Fatal("database connection failed; check TASKS_DSN and PostgreSQL")
	}
	pool, _ := db.DB()
	defer pool.Close()
	srv := &http.Server{Addr: "127.0.0.1:8080", Handler: newRouter(db), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	log.Println("http://127.0.0.1:8080")
	log.Fatal(srv.ListenAndServe())
}
