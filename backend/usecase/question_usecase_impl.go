package usecase

import (
	"github.com/pphee/interview-question-008/dto"
	"github.com/pphee/interview-question-008/entity"
	"github.com/pphee/interview-question-008/repository"
)

type questionUseCaseImpl struct {
	repo repository.QuestionRepository
}

func NewQuestionUseCase(repo repository.QuestionRepository) QuestionUseCase {
	return &questionUseCaseImpl{repo: repo}
}

func toResponse(q entity.Question) dto.QuestionResponse {
	return dto.QuestionResponse{
		ID:           q.ID,
		Number:       q.Number,
		QuestionText: q.QuestionText,
		Choice1:      q.Choice1,
		Choice2:      q.Choice2,
		Choice3:      q.Choice3,
		Choice4:      q.Choice4,
		CreatedAt:    q.CreatedAt,
	}
}

func (uc *questionUseCaseImpl) GetAllQuestions() ([]dto.QuestionResponse, error) {
	questions, err := uc.repo.FindAll()
	if err != nil {
		return nil, err
	}
	responses := make([]dto.QuestionResponse, len(questions))
	for i, q := range questions {
		responses[i] = toResponse(q)
	}
	return responses, nil
}

func (uc *questionUseCaseImpl) AddQuestion(req *dto.CreateQuestionRequest) (*dto.QuestionResponse, error) {
	existing, err := uc.repo.FindAll()
	if err != nil {
		return nil, err
	}
	q := entity.Question{
		Number:       len(existing) + 1,
		QuestionText: req.QuestionText,
		Choice1:      req.Choice1,
		Choice2:      req.Choice2,
		Choice3:      req.Choice3,
		Choice4:      req.Choice4,
	}
	if err := uc.repo.Create(&q); err != nil {
		return nil, err
	}
	res := toResponse(q)
	return &res, nil
}

func (uc *questionUseCaseImpl) DeleteQuestion(id uint) error {
	if err := uc.repo.Delete(id); err != nil {
		return err
	}
	return uc.repo.ReNumberAll()
}
