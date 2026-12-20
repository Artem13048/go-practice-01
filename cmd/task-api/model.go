package main

import "time"

type Project struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
type Task struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	ProjectID int64     `json:"project_id"`
	Project   Project   `json:"project" gorm:"foreignKey:ProjectID;references:ID"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	Priority  int16     `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
}
type createRequest struct {
	ProjectID int64  `json:"project_id" binding:"required,gt=0"`
	Title     string `json:"title" binding:"required"`
	Priority  int16  `json:"priority" binding:"required,min=1,max=3"`
}
type updateRequest struct {
	Title    string `json:"title" binding:"required"`
	Status   string `json:"status" binding:"required,oneof=new done"`
	Priority int16  `json:"priority" binding:"required,min=1,max=3"`
}
