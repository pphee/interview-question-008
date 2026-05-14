package main

import (
	"fmt"
	"log"
	"os"

	"github.com/pphee/interview-question-008/entity"
	"github.com/pphee/interview-question-008/handler"
	"github.com/pphee/interview-question-008/repository"
	"github.com/pphee/interview-question-008/usecase"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(&entity.Question{}); err != nil {
		log.Fatalf("failed to auto migrate: %v", err)
	}

	repo := repository.NewQuestionRepository(db)
	uc := usecase.NewQuestionUseCase(repo)
	h := handler.NewQuestionHandler(uc)

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/api/questions", h.GetAll)
	r.POST("/api/questions", h.Add)
	r.DELETE("/api/questions/:id", h.Delete)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
