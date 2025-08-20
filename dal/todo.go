package dal

import (
	"gotraining/database"
	"time"
)

type Task struct {
	ID          uint    `gorm:"primaryKey"`
	BoardID     uint    `gorm:"not null;index:idx_tasks_board_col_pos,priority:1"`
	ColumnID    uint    `gorm:"not null;index:idx_tasks_board_col_pos,priority:2"`
	Title       string  `gorm:"type:text;not null"`
	Description string  `gorm:"type:text"`
	Position    float64 `gorm:"not null;default:0;index:idx_tasks_board_col_pos,priority:3"`
	Version     int     `gorm:"not null;default:1"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Board struct {
	ID         int
	BoardId    int
	Key        string
	Name       string
	Order      int
	IsArchived bool
	CreatedAt  string
	UpdatedAt  string
}

func CreateTaskDb(task *Task) error {
	// Logic to create a task in the database
	return database.DB.Create(&task).Error
}

func CreateBoardDb(board *Board) error {
	return database.DB.Create(&board).Error
}
