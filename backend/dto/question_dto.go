package dto

import "time"

type CreateQuestionRequest struct {
	QuestionText string `json:"question_text" binding:"required"`
	Choice1      string `json:"choice1" binding:"required"`
	Choice2      string `json:"choice2" binding:"required"`
	Choice3      string `json:"choice3" binding:"required"`
	Choice4      string `json:"choice4" binding:"required"`
}

type QuestionResponse struct {
	ID           uint      `json:"id"`
	Number       int       `json:"number"`
	QuestionText string    `json:"question_text"`
	Choice1      string    `json:"choice1"`
	Choice2      string    `json:"choice2"`
	Choice3      string    `json:"choice3"`
	Choice4      string    `json:"choice4"`
	CreatedAt    time.Time `json:"created_at"`
}
