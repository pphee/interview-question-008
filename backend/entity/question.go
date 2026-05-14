package entity

import "time"

type Question struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Number       int       `json:"number"`
	QuestionText string    `json:"question_text"`
	Choice1      string    `json:"choice1"`
	Choice2      string    `json:"choice2"`
	Choice3      string    `json:"choice3"`
	Choice4      string    `json:"choice4"`
	CreatedAt    time.Time `json:"created_at"`
}
