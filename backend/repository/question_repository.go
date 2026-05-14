package repository

import "github.com/pphee/interview-question-008/entity"

type QuestionRepository interface {
	FindAll() ([]entity.Question, error)
	Create(q *entity.Question) error
	Delete(id uint) error
	ReNumberAll() error
}
