package repository

import (
	"github.com/pphee/interview-question-008/entity"
	"gorm.io/gorm"
)

type questionRepositoryImpl struct {
	db *gorm.DB
}

func NewQuestionRepository(db *gorm.DB) QuestionRepository {
	return &questionRepositoryImpl{db: db}
}

func (r *questionRepositoryImpl) FindAll() ([]entity.Question, error) {
	var questions []entity.Question
	if err := r.db.Order("number ASC").Find(&questions).Error; err != nil {
		return nil, err
	}
	return questions, nil
}

func (r *questionRepositoryImpl) Create(q *entity.Question) error {
	return r.db.Create(q).Error
}

func (r *questionRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&entity.Question{}, id).Error
}

func (r *questionRepositoryImpl) ReNumberAll() error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var questions []entity.Question
		if err := tx.Order("created_at ASC").Find(&questions).Error; err != nil {
			return err
		}
		for i, q := range questions {
			if err := tx.Model(&entity.Question{}).Where("id = ?", q.ID).Update("number", i+1).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
