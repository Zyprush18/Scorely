package request

import "github.com/Zyprush18/Scorely/helper"

type Login struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type Register struct {
	Email    string        `json:"email" validate:"required,email"`
	Password string        `json:"password" validate:"required,min=6"`
	Name     string        `json:"name" validate:"required,min=3"`
	Nisn     string        `json:"nisn" validate:"required,min=10,max=10"`
	Gender   string        `json:"gender" validate:"required"`
	Address  string        `json:"address" validate:"required,min=3"`
	Phone    string        `json:"phone" validate:"required,min=10,numeric"`
	ClassId  uint          `json:"class_id" validate:"required"`
	Model    helper.Models `gorm:"embedded" json:"-"`
}