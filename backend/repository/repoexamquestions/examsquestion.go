package repoexamquestions

import (
	"context"
	"fmt"

	"github.com/Zyprush18/Scorely/models/entity"
	"gorm.io/gorm"
)

type RepoExamQuest interface {
	GetAll(ctx context.Context, Search, Sort, coderole string, Page, Perpage, user_id, idexam int) ([]entity.Exam_Questions, int64, error)
	Create(ctx context.Context, data *entity.Exam_Questions) error
	CreateWithOptions(ctx context.Context, data *entity.Exam_Questions, options []entity.Option_Questions) error
	Update(ctx context.Context, id int, data *entity.Exam_Questions, options []entity.Option_Questions) error
	Delete(ctx context.Context, id int) error
	Show(ctx context.Context, id, user_id, exam_id int, coderole string) (*entity.Exam_Questions, error)
	VerifyExamAccess(ctx context.Context, userid, examId int, coderole string) error
}

type MysqlStruct struct {
	db *gorm.DB
}

func ConnectDB(d *gorm.DB) RepoExamQuest {
	return &MysqlStruct{db: d}
}

func (m *MysqlStruct) GetAll(ctx context.Context, Search, Sort, coderole string, Page, Perpage, user_id, idexam int) ([]entity.Exam_Questions, int64, error) {
	var modelexamquestion []entity.Exam_Questions
	var count int64
	order := fmt.Sprintf("exam_questions.created_at %s", Sort)
	offset := (Page - 1) * Perpage
	query := m.CheckRole(m.db.WithContext(ctx), user_id, idexam, coderole).Where("exam_questions.question LIKE ?", "%"+Search+"%")

	if err := query.Count(&count).Order(order).Limit(Perpage).Offset(offset).Find(&modelexamquestion).Error; err != nil {
		return nil, 0, err
	}

	return modelexamquestion, count, nil
}

func (m *MysqlStruct) VerifyExamAccess(ctx context.Context, userid, examId int, coderole string) error {
	query := m.db.WithContext(ctx).Model(&entity.Exams{})
	if coderole == "teacher" {
		query = query.Joins("JOIN teacher_subjects AS ts ON ts.id_teacher_subject = exams.teacher_subject_id").Joins("JOIN teachers AS t ON t.id_teacher = ts.id_teachers").Where("t.user_id = ? AND exams.id_exam = ?", userid, examId)
	} else {
		query = query.Where("exams.id_exam = ?", examId)
	}
	return query.First(&entity.Exams{}).Error
}

func (m *MysqlStruct) Create(ctx context.Context, data *entity.Exam_Questions) error {
	if err := m.db.WithContext(ctx).Table("exam_questions").Create(data).Error; err != nil {
		return err
	}
	return nil
}

func (m *MysqlStruct) CreateWithOptions(ctx context.Context, data *entity.Exam_Questions, options []entity.Option_Questions) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(data).Error; err != nil {
			return err
		}
		for i := range options {
			options[i].ExamQuestionId = data.IdExamQuestion
		}
		if len(options) > 0 {
			return tx.Create(&options).Error
		}
		return nil
	})
}

func (m *MysqlStruct) Update(ctx context.Context, id int, data *entity.Exam_Questions, options []entity.Option_Questions) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&entity.Exam_Questions{}).Where("id_exam_question = ?", id).Update("question", data.Question)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		if err := tx.Where("exam_question_id = ?", id).Delete(&entity.Option_Questions{}).Error; err != nil {
			return err
		}
		for i := range options {
			options[i].ExamQuestionId = uint(id)
		}
		if len(options) > 0 {
			return tx.Create(&options).Error
		}
		return nil
	})
}

func (m *MysqlStruct) Delete(ctx context.Context, id int) error {
	result := m.db.WithContext(ctx).Delete(&entity.Exam_Questions{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (m *MysqlStruct) Show(ctx context.Context, id, user_id, exam_id int, coderole string) (*entity.Exam_Questions, error) {
	var modelexamquestion entity.Exam_Questions
	query := m.CheckRole(m.db.WithContext(ctx), user_id, exam_id, coderole)
	if err := query.Where("exam_questions.id_exam_question = ?", id).First(&modelexamquestion).Error; err != nil {
		return nil, err
	}
	return &modelexamquestion, nil
}

func (m *MysqlStruct) CheckRole(d *gorm.DB, userid, idexam int, coderole string) *gorm.DB {
	query := d.Model(&entity.Exam_Questions{}).Preload("Exam.TeacherSubject.Subject").Preload("OptionQuestion", func(db *gorm.DB) *gorm.DB { return db.Order("`option` ASC") })
	switch coderole {
	case "teacher":
		return query.Joins("JOIN exams AS e ON e.id_exam = exam_questions.exam_id").Joins("JOIN teacher_subjects AS ts ON ts.id_teacher_subject = e.teacher_subject_id").Joins("JOIN teachers AS t ON t.id_teacher = ts.id_teachers").Where("t.user_id = ? AND e.id_exam = ?", userid, idexam)
	default:
		return query.Where("exam_questions.exam_id = ?", idexam)
	}
}