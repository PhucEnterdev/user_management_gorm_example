package repository

import (
	"enterdev.com.vn/internal/models"
	"github.com/gin-gonic/gin"
)

type UserRepo interface {
	FindByID(ID int, user *models.User) error
	Create(user *models.User) error
	Update(ctx *gin.Context, ID int, user *models.User) error
	Delete(ID int) error
}
