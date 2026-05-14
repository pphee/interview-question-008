package handler

import (
	"net/http"
	"strconv"

	"github.com/pphee/interview-question-008/dto"
	"github.com/pphee/interview-question-008/usecase"
	"github.com/gin-gonic/gin"
)

type QuestionHandler struct {
	uc usecase.QuestionUseCase
}

func NewQuestionHandler(uc usecase.QuestionUseCase) *QuestionHandler {
	return &QuestionHandler{uc: uc}
}

func (h *QuestionHandler) GetAll(c *gin.Context) {
	questions, err := h.uc.GetAllQuestions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, questions)
}

func (h *QuestionHandler) Add(c *gin.Context) {
	var req dto.CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.uc.AddQuestion(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *QuestionHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.uc.DeleteQuestion(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
