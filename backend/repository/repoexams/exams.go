package repoexams

import (
	"context"
	"errors"
	"fmt"

	"github.com/Zyprush18/Scorely/models/entity"
	"gorm.io/gorm"
)

type RepoExams interface {
	GetAll(ctx context.Context, Search, Sort string, Page, Perpage int) ([]entity.Exams, int64, error)
	FindByidTeacher(ctx context.Context, Search, Sort string, Page, Perpage, id int) ([]entity.Exams, int64, error)
	Create(ctx context.Context, data *entity.Exams) error
	Show(ctx context.Context, id, userid int, coderole string) (*entity.Exams, error)
	Update(ctx context.Context, id int, data *entity.Exams) error
	Delete(ctx context.Context, id, userid int, coderole string) error

	TxExams(ctx context.Context, fn func(repo RepoExams) error) error
	CheckRoleforCreateOrUpdate(ctx context.Context, role string, user_id, subject_id int, teacher_id *uint) (uint, error)
	ClassExists(ctx context.Context, id uint) (bool, error)
}

type MysqlStruct struct {
	db *gorm.DB
}

func ConnectDb(d *gorm.DB) RepoExams {
	return &MysqlStruct{db: d}
}

func (m *MysqlStruct) WithTx(d *gorm.DB) RepoExams {
	return &MysqlStruct{db: d}
}

func (m *MysqlStruct) TxExams(ctx context.Context, fn func(repo RepoExams) error) error {
	tx := m.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	repo := m.WithTx(tx)
	err := fn(repo)
	if err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

func (m *MysqlStruct) GetAll(ctx context.Context, Search, Sort string, Page, Perpage int) ([]entity.Exams, int64, error) {
	var modelexam []entity.Exams
	var count int64
	order := fmt.Sprintf("exams.created_at %s", Sort)
	offset := (Page - 1) * Perpage

	if err := m.db.WithContext(ctx).Model(&entity.Exams{}).Preload("TeacherSubject.Subject").Preload("ExamQuestion.OptionQuestion", func(db *gorm.DB) *gorm.DB { return db.Order("`option` ASC") }).Where("exams.name_exams LIKE ?", "%"+Search+"%").Count(&count).Order(order).Limit(Perpage).Offset(offset).Find(&modelexam).Error; err != nil {
		return nil, 0, err
	}

	return modelexam, count, nil
}

func (m *MysqlStruct) FindByidTeacher(ctx context.Context, Search, Sort string, Page, Perpage, id int) ([]entity.Exams, int64, error) {
	var finddata []entity.Exams
	var count int64
	order := fmt.Sprintf("exams.created_at %s", Sort)
	offset := (Page - 1) * Perpage

	if err := m.db.WithContext(ctx).Model(&entity.Exams{}).Preload("TeacherSubject.Subject").Preload("ExamQuestion.OptionQuestion", func(db *gorm.DB) *gorm.DB { return db.Order("`option` ASC") }).Joins("JOIN teacher_subjects AS ts ON ts.id_teacher_subject = exams.teacher_subject_id").Joins("JOIN subjects AS s ON s.id_subject = ts.id_subjects").Joins("JOIN teachers AS t ON t.id_teacher = ts.id_teachers").Where("t.user_id = ?", id).Where("exams.name_exams LIKE ?", "%"+Search+"%").Count(&count).Order(order).Limit(Perpage).Offset(offset).Find(&finddata).Error; err != nil {
		return nil, 0, err
	}

	return finddata, count, nil
}

func (m *MysqlStruct) Create(ctx context.Context, data *entity.Exams) error {
	return m.db.WithContext(ctx).Model(&entity.Exams{}).Create(data).Error
}

func (m *MysqlStruct) Show(ctx context.Context, id, userid int, coderole string) (*entity.Exams, error) {
	var modelexam entity.Exams
	query := m.db.WithContext(ctx).Model(&entity.Exams{}).Preload("TeacherSubject.Subject").Preload("ExamQuestion.OptionQuestion", func(db *gorm.DB) *gorm.DB { return db.Order("`option` ASC") })
	switch coderole {
	case "admin":
		if err := query.Where("id_exam = ?", id).First(&modelexam).Error; err != nil {
			return nil, err
		}
	case "teacher":
		if err := query.Joins("JOIN teacher_subjects AS ts ON ts.id_teacher_subject = exams.teacher_subject_id").Joins("JOIN subjects AS s ON s.id_subject = ts.id_subjects").Joins("JOIN teachers AS t ON t.id_teacher = ts.id_teachers").Where("t.user_id = ? AND id_exam = ?", userid, id).First(&modelexam).Error; err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("invalid code Role")
	}

	return &modelexam, nil
}

func (m *MysqlStruct) Update(ctx context.Context, id int, data *entity.Exams) error {
	result := m.db.WithContext(ctx).Model(&entity.Exams{}).Where("id_exam = ?", id).Updates(data)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (m *MysqlStruct) Delete(ctx context.Context, id, userid int, coderole string) error {
	query := m.db.WithContext(ctx).Model(&entity.Exams{}).Where("id_exam = ?", id)
	if coderole == "teacher" {
		query = query.Where("teacher_subject_id IN (?)",
			m.db.Model(&entity.TeacherSubjects{}).Select("teacher_subjects.id_teacher_subject").Joins("JOIN teachers AS t ON t.id_teacher = teacher_subjects.id_teachers").Where("t.user_id = ?", userid),
		)
	}
	result := query.Delete(&entity.Exams{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *MysqlStruct) CheckRoleforCreateOrUpdate(ctx context.Context, role string, user_id, subject_id int, teacher_id *uint) (uint, error) {
	var model_teachersubject entity.TeacherSubjects
	query := r.db.WithContext(ctx).Model(&entity.TeacherSubjects{})
	switch role {
	case "teacher":
		if err := query.Joins("JOIN teachers AS t ON t.id_teacher = teacher_subjects.id_teachers").Where("t.user_id = ? AND id_subjects = ?", user_id, subject_id).First(&model_teachersubject).Error; err != nil {
			return 0, err
		}
		return model_teachersubject.IdTeacherSubject, nil
	default:
		if teacher_id == nil {
			return 0, ErrTeacherRequired
		}
		if err := query.Where("id_teachers = ? AND id_subjects = ?", teacher_id, subject_id).First(&model_teachersubject).Error; err != nil {
			return 0, err
		}
		return model_teachersubject.IdTeacherSubject, nil
	}
}

func (m *MysqlStruct) ClassExists(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := m.db.WithContext(ctx).Model(&entity.Class{}).Where("id_class = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

var ErrTeacherRequired = errors.New("teacher_id is required")