package request

import "github.com/Zyprush18/Scorely/helper"

type Exam_Questions struct {
	Question       string `json:"question" validate:"required"`
	ExamId         uint   `json:"exam_id"`
	Options        []Option_Questions `json:"options" validate:"required,min=2,max=5,dive"`

	Model helper.Models `gorm:"embedded"`
}

type Option_Questions struct {
	Option            string `json:"option" validate:"required,len=1"`
	DescriptionOption string `json:"description_option" validate:"required"`
	IsCorrect         bool   `json:"is_correct"`
}