package main

import (
	"context"
	"log"
	"time"

	"enterdev.com.vn/internal/config"
	"enterdev.com.vn/internal/handler"
	"enterdev.com.vn/internal/repository"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/lpernett/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB *gorm.DB
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found")
	}

	config := config.NewConfig()
	dns := config.DNS()

	DB, err = gorm.Open(postgres.Open(dns), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("error open db connection", err)
	}
	sqlDB, err := DB.DB()
	if err != nil {
		log.Printf("cannot get sql.DB %s", err)
	}

	sqlDB.SetMaxIdleConns(10)                  // Số kết nối nhàn rỗi tối đa
	sqlDB.SetMaxOpenConns(30)                  // Số kết nối tôi đa
	sqlDB.SetConnMaxLifetime(30 * time.Minute) // Đóng kết nối sau 30 phút
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)  // Đóng kết nối nhàn rỗi sau 5 phút

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		panic(err)
	}

	log.Println("connected to DB")

	server := gin.Default()

	userRepo := repository.NewSQLRepositoryUser(DB)
	userHandler := handler.NewUserHandler(userRepo)

	server.POST("/api/v1/users", userHandler.CreateUser)
	server.GET("/api/v1/users/:id", userHandler.GetUserByID)
	server.PUT("/api/v1/users/:id", userHandler.UpdateUserByID)
	server.DELETE("/api/v1/users/:id", userHandler.DeleteUserByID)

	server.Run(":7979")
}
