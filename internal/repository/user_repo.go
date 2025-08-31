package repository

import (
	"fmt"
	"log"

	"enterdev.com.vn/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SQLRepositoryUser struct {
	db *gorm.DB
}

func NewSQLRepositoryUser(db *gorm.DB) UserRepo {
	return &SQLRepositoryUser{
		db: db,
	}
}

func (s *SQLRepositoryUser) Create(user *models.User) error {
	if err := s.db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	log.Println("Create User from Repo")
	return nil
}

func (s *SQLRepositoryUser) FindByID(ID int, user *models.User) error {
	if err := s.db.First(&user, ID).Error; err != nil {
		return err
	}
	return nil
}

func (s *SQLRepositoryUser) Update(ctx *gin.Context, ID int, user *models.User) error {
	// Method 1
	// var updateUser models.User
	// if err := s.db.First(&updateUser, ID).Error; err != nil {
	// 	return err
	// }
	// // update user
	// updateUser.Name = user.Name
	// updateUser.Email = user.Email

	// s.db.Save(&updateUser)

	// user.ID = ID
	// return nil

	// Method 2
	var updateUser models.User
	if err := s.db.First(&updateUser, ID).Error; err != nil {
		return err
	}
	err := s.db.Model(&updateUser).
		Where("user_id = ?", ID).
		Updates(map[string]interface{}{
			"name":  user.Name,
			"email": user.Email,
		}).Error
	if err != nil {
		return err
	}
	user.ID = ID
	return nil
}

func (s *SQLRepositoryUser) Delete(ID int) error {
	var existedUser models.User
	if err := s.db.First(&existedUser, ID).Error; err != nil {
		return err
	}
	err := s.db.Delete(existedUser, ID).Error
	if err != nil {
		return err
	}
	return nil
}
