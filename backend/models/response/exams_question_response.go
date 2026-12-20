package response

import (
	"github.com/Zyprush18/Scorely/helper"
	"github.com/Zyprush18/Scorely/models/entity"
)

type ExamOption struct {
	IdOptionQuestion  uint   `json:"id_option_question"`
	Option            string `json:"option"`
	DescriptionOption string `json:"description_option"`
	IsCorrect         bool   `json:"is_correct"`
}

type Exam_Questions struct {
	IdExamQuestion uint          `json:"id_exam_question"`
	Question       string        `json:"question"`
	ExamId         uint          `json:"exam_id"`
	Exam           Exams         `json:"exam,omitempty"`
	Options        []ExamOption  `json:"options,omitempty"`
	Model          helper.Models `gorm:"embedded" json:"model"`
}

func ParseExamsQuest(data []entity.Exam_Questions) (resp []Exam_Questions) {
	resp = make([]Exam_Questions, 0, len(data))
	for _, v := range data {
		resp = append(resp, mapExamQuest(v))
	}
	return resp
}

func mapExamQuest(v entity.Exam_Questions) Exam_Questions {
	subject := Subjects{}
	exam := Exams{}
	if v.Exam != nil {
		if v.Exam.TeacherSubject != nil {
			subject = Subjects{IdSubject: v.Exam.TeacherSubject.Subject.IdSubject, NameSubject: v.Exam.TeacherSubject.Subject.NameSubject, Semester: v.Exam.TeacherSubject.Subject.Semester, Model: v.Exam.TeacherSubject.Subject.Model}
		}
		exam = Exams{IdExam: v.Exam.IdExam, NameExams: v.Exam.NameExams, Dates: v.Exam.Dates, StartLesson: v.Exam.StartLesson, EndLesson: v.Exam.EndLesson, TeacherSubjectId: v.Exam.TeacherSubjectId, ClassId: v.Exam.ClassId, Subject: subject, Model: v.Exam.Model}
	}

	opts := make([]ExamOption, 0, len(v.OptionQuestion))
	for _, o := range v.OptionQuestion {
		opts = append(opts, ExamOption{IdOptionQuestion: o.IdOptionQuestion, Option: o.Option, DescriptionOption: o.DescriptionOption, IsCorrect: o.IsCorrect})
	}

	return Exam_Questions{IdExamQuestion: v.IdExamQuestion, Question: v.Question, ExamId: v.ExamId, Exam: exam, Options: opts, Model: v.Model}
}

func MapExamQuest(v *entity.Exam_Questions) Exam_Questions {
	if v == nil {
		return Exam_Questions{}
	}
	return mapExamQuest(*v)
}