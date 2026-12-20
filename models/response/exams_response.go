package response

import (
	"time"

	"github.com/Zyprush18/Scorely/helper"
	"github.com/Zyprush18/Scorely/models/entity"
)

type Exams struct {
	IdExam           uint             `json:"id_exam"`
	NameExams        string           `json:"name_exam"`
	Dates            time.Time        `json:"date"`
	StartLesson      string           `json:"start_lesson"`
	EndLesson        string           `json:"end_lesson"`
	TeacherSubjectId uint             `json:"teacher_subject_id"`
	ClassId          uint             `json:"class_id"`
	Subject          Subjects         `json:"subject"`
	ExamQuestion     []Exam_Questions `json:"exam_question,omitempty"`
	Model            helper.Models    `gorm:"embedded" json:"model"`
}

func ParseExams(data []entity.Exams) (resp []Exams) {
	resp = make([]Exams, 0, len(data))
	for _, v := range data {
		resp = append(resp, mapExam(v))
	}
	return resp
}

func mapExam(v entity.Exams) Exams {
	subject := Subjects{}
	if v.TeacherSubject != nil {
		subject = Subjects{
			IdSubject:   v.TeacherSubject.Subject.IdSubject,
			NameSubject: v.TeacherSubject.Subject.NameSubject,
			Semester:    v.TeacherSubject.Subject.Semester,
			Model:       v.TeacherSubject.Subject.Model,
		}
	}
	return Exams{
		IdExam:           v.IdExam,
		NameExams:        v.NameExams,
		Dates:            v.Dates,
		StartLesson:      v.StartLesson,
		EndLesson:        v.EndLesson,
		TeacherSubjectId: v.TeacherSubjectId,
		ClassId:          v.ClassId,
		Subject:          subject,
		ExamQuestion:     ParseExamsQuest(v.ExamQuestion),
		Model:            v.Model,
	}
}

func MapExam(v *entity.Exams) Exams {
	if v == nil {
		return Exams{}
	}
	return mapExam(*v)
}