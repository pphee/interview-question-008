package usecase

import "github.com/pphee/interview-question-008/dto"

type QuestionUseCase interface {
	GetAllQuestions() ([]dto.QuestionResponse, error)
	AddQuestion(req *dto.CreateQuestionRequest) (*dto.QuestionResponse, error)
	DeleteQuestion(id uint) error
}
