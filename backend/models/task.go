package models

import "gorm.io/gorm"

type Task struct {
	gorm.Model
	Title       string `json:"title" gorm:"not null"`
	Description string `json:"description"`
	Completed   bool   `json:"completed" gorm:"default:false"`
	Priority    int    `json:"priority" gorm:"default:1"`
	UserID      uint   `json:"user_id"`
}
