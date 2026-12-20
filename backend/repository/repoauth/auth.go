package repoauth

import (
	"context"

	"github.com/Zyprush18/Scorely/models/entity"
	"gorm.io/gorm"
)

type RepoAuth interface {
	Login(ctx context.Context, email string) (*entity.Users, error)
	Register(ctx context.Context, data *entity.Users) error
	RegisterStudent(ctx context.Context, user *entity.Users, student *entity.Students) error
	FindRoleByCode(ctx context.Context, code string) (*entity.Roles, error)
	ClassExists(ctx context.Context, id uint) (bool, error)
}

type MysqlStruct struct {
	db *gorm.DB
}

func ConnectDb(d *gorm.DB) RepoAuth {
	return &MysqlStruct{db: d}
}

func (m *MysqlStruct) Login(ctx context.Context, email string) (*entity.Users, error) {
	var model_user entity.Users
	if err := m.db.WithContext(ctx).Model(&model_user).Preload("Role").Where("email = ?", email).First(&model_user).Error; err != nil {
		return nil, err
	}

	return &model_user, nil
}

func (m *MysqlStruct) Register(ctx context.Context, data *entity.Users) error {
	if err := m.db.WithContext(ctx).Create(data).Error; err != nil {
		return err
	}

	return nil
}

func (m *MysqlStruct) RegisterStudent(ctx context.Context, user *entity.Users, student *entity.Students) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		student.UserId = user.IdUser
		if err := tx.Create(student).Error; err != nil {
			return err
		}
		return nil
	})
}

func (m *MysqlStruct) FindRoleByCode(ctx context.Context, code string) (*entity.Roles, error) {
	var role entity.Roles
	if err := m.db.WithContext(ctx).Where("code_role = ?", code).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (m *MysqlStruct) ClassExists(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := m.db.WithContext(ctx).Model(&entity.Class{}).Where("id_class = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}