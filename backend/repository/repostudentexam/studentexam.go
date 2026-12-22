package repostudentexam

import (
	"context"
	"errors"
	"fmt"

	"github.com/Zyprush18/Scorely/models/entity"
	"gorm.io/gorm"
)

var ErrAlreadySubmitted = errors.New("exam already submitted")
var ErrAnswerMismatch = errors.New("answers must cover every question exactly once")
var ErrInvalidOption = errors.New("invalid option")
var ErrExamNotFound = errors.New("exam not found for this student")
var ErrNotSubmitted = errors.New("exam not submitted yet")
var ErrExamNotActive = errors.New("exam is not active")
var ErrExamNoQuestions = errors.New("exam has no questions")

type RepoStudentExam interface {
	FindStudentByUserID(ctx context.Context, userID int) (*entity.Students, error)
	ListExams(ctx context.Context, classID int, search, sort string, page, perpage int) ([]entity.Exams, int64, error)
	ShowExam(ctx context.Context, examID, classID int) (*entity.Exams, error)
	AnswersByStudent(ctx context.Context, studentID, examID int) ([]entity.Answer_Questions, error)
	HasSubmitted(ctx context.Context, studentID, examID int) (bool, error)
	Submit(ctx context.Context, answers []entity.Answer_Questions) error
	AnswersByExam(ctx context.Context, examID int) ([]entity.Answer_Questions, error)
	CountQuestions(ctx context.Context, examID int) (int, error)
	SubmittedExamIDs(ctx context.Context, studentID int) (map[uint]bool, error)
}

type MysqlStruct struct {
	db *gorm.DB
}

func ConnectDb(d *gorm.DB) RepoStudentExam {
	return &MysqlStruct{db: d}
}

func (m *MysqlStruct) FindStudentByUserID(ctx context.Context, userID int) (*entity.Students, error) {
	var student entity.Students
	if err := m.db.WithContext(ctx).Where("user_id = ?", userID).First(&student).Error; err != nil {
		return nil, err
	}
	return &student, nil
}

func (m *MysqlStruct) ListExams(ctx context.Context, classID int, search, sort string, page, perpage int) ([]entity.Exams, int64, error) {
	var exams []entity.Exams
	var count int64
	offset := (page - 1) * perpage
	order := fmt.Sprintf("exams.created_at %s", sort)

	if err := m.db.WithContext(ctx).Model(&entity.Exams{}).Preload("TeacherSubject.Subject").
		Where("class_id = ? AND name_exams LIKE ?", classID, "%"+search+"%").
		Count(&count).Order(order).Limit(perpage).Offset(offset).Find(&exams).Error; err != nil {
		return nil, 0, err
	}
	return exams, count, nil
}

func (m *MysqlStruct) ShowExam(ctx context.Context, examID, classID int) (*entity.Exams, error) {
	var exam entity.Exams
	q := m.db.WithContext(ctx).Model(&entity.Exams{}).
		Preload("TeacherSubject.Subject").
		Preload("ExamQuestion.OptionQuestion", func(db *gorm.DB) *gorm.DB { return db.Order("`option` ASC") }).
		Where("id_exam = ?", examID)
	if classID > 0 {
		q = q.Where("class_id = ?", classID)
	}
	if err := q.First(&exam).Error; err != nil {
		return nil, err
	}
	return &exam, nil
}

func (m *MysqlStruct) AnswersByStudent(ctx context.Context, studentID, examID int) ([]entity.Answer_Questions, error) {
	var answers []entity.Answer_Questions
	if err := m.db.WithContext(ctx).Where("student_id = ? AND exam_id = ?", studentID, examID).Find(&answers).Error; err != nil {
		return nil, err
	}
	return answers, nil
}

func (m *MysqlStruct) HasSubmitted(ctx context.Context, studentID, examID int) (bool, error) {
	var count int64
	if err := m.db.WithContext(ctx).Model(&entity.Answer_Questions{}).
		Where("student_id = ? AND exam_id = ?", studentID, examID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (m *MysqlStruct) Submit(ctx context.Context, answers []entity.Answer_Questions) error {
	if len(answers) == 0 {
		return ErrAnswerMismatch
	}
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&entity.Answer_Questions{}).
			Where("student_id = ? AND exam_id = ?", answers[0].StudentId, answers[0].ExamId).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrAlreadySubmitted
		}
		if err := tx.Create(&answers).Error; err != nil {
			return err
		}
		return nil
	})
}

func (m *MysqlStruct) CountQuestions(ctx context.Context, examID int) (int, error) {
	var count int64
	if err := m.db.WithContext(ctx).Model(&entity.Exam_Questions{}).Where("exam_id = ?", examID).Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}

func (m *MysqlStruct) AnswersByExam(ctx context.Context, examID int) ([]entity.Answer_Questions, error) {
	var answers []entity.Answer_Questions
	if err := m.db.WithContext(ctx).Preload("Student").Where("exam_id = ?", examID).Find(&answers).Error; err != nil {
		return nil, err
	}
	return answers, nil
}

func (m *MysqlStruct) SubmittedExamIDs(ctx context.Context, studentID int) (map[uint]bool, error) {
	type row struct{ ExamId uint }
	var rows []row
	if err := m.db.WithContext(ctx).Model(&entity.Answer_Questions{}).Select("DISTINCT exam_id").Where("student_id = ?", studentID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := map[uint]bool{}
	for _, r := range rows {
		out[r.ExamId] = true
	}
	return out, nil
}