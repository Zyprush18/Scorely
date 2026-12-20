package serviceexam

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Zyprush18/Scorely/helper"
	"github.com/Zyprush18/Scorely/models/entity"
	"github.com/Zyprush18/Scorely/models/request"
	"github.com/Zyprush18/Scorely/models/response"
	"github.com/Zyprush18/Scorely/repository/repoexams"
)

type ServiceExams interface {
	GetAllExams(ctx context.Context, Search, Sort string, Page, Perpage int) ([]response.Exams, int64, error)
	FindExamsbyIdTeacher(ctx context.Context, Search, Sort string, Page, Perpage, id int) ([]response.Exams, int64, error)
	CreateExams(ctx context.Context, data *request.Exams, role string, user_id, subject_id int) error
	ShowExams(ctx context.Context, id, userid int, coderole string) (*response.Exams, error)
	UpdateExam(ctx context.Context, data *request.Exams, role string, id, userid int) error
	DeleteExam(ctx context.Context, id, userid int, coderole string) error
}

var ErrSubjectRequired = errors.New("subject_id is required")
var ErrClassNotFound = errors.New("class not found")
var ErrInvalidSchedule = errors.New("invalid exam schedule")

type RepoExams struct {
	repo repoexams.RepoExams
}

func ConnectRepo(r repoexams.RepoExams) ServiceExams {
	return &RepoExams{repo: r}
}

func (r *RepoExams) GetAllExams(ctx context.Context, Search, Sort string, Page, Perpage int) ([]response.Exams, int64, error) {
	entities, count, err := r.repo.GetAll(ctx, Search, Sort, Page, Perpage)
	if err != nil {
		return nil, 0, err
	}
	return response.ParseExams(entities), count, nil
}

func (r *RepoExams) FindExamsbyIdTeacher(ctx context.Context, Search, Sort string, Page, Perpage, id int) ([]response.Exams, int64, error) {
	entities, count, err := r.repo.FindByidTeacher(ctx, Search, Sort, Page, Perpage, id)
	if err != nil {
		return nil, 0, err
	}
	return response.ParseExams(entities), count, nil
}

func (r *RepoExams) CreateExams(ctx context.Context, data *request.Exams, role string, user_id, subject_id int) error {
	if err := validateSchedule(data.Dates, data.StartLesson, data.EndLesson); err != nil {
		return err
	}
	return r.repo.TxExams(ctx, func(repo repoexams.RepoExams) error {
		if err := r.ensureClass(ctx, repo, data.ClassId); err != nil {
			return err
		}
		date, err := time.Parse("2006-01-02", data.Dates)
		if err != nil {
			return ErrInvalidSchedule
		}

		idts, err := repo.CheckRoleforCreateOrUpdate(ctx, role, user_id, subject_id, data.TeacherId)
		if err != nil {
			return err
		}

		ent := &entity.Exams{
			NameExams:        data.NameExams,
			Dates:            date,
			StartLesson:      data.StartLesson,
			EndLesson:        data.EndLesson,
			ClassId:          data.ClassId,
			TeacherSubjectId: idts,
			Model: helper.Models{
				CreatedAt: time.Now(),
			},
		}
		return repo.Create(ctx, ent)
	})
}

func (r *RepoExams) ShowExams(ctx context.Context, id, userid int, coderole string) (*response.Exams, error) {
	ent, err := r.repo.Show(ctx, id, userid, coderole)
	if err != nil {
		return nil, err
	}
	resp := response.MapExam(ent)
	return &resp, nil
}

func (r *RepoExams) UpdateExam(ctx context.Context, data *request.Exams, role string, id, userid int) error {
	if data.SubjectId == nil {
		return ErrSubjectRequired
	}
	if err := validateSchedule(data.Dates, data.StartLesson, data.EndLesson); err != nil {
		return err
	}
	return r.repo.TxExams(ctx, func(repo repoexams.RepoExams) error {
		if err := r.ensureClass(ctx, repo, data.ClassId); err != nil {
			return err
		}
		date, err := time.Parse("2006-01-02", data.Dates)
		if err != nil {
			return ErrInvalidSchedule
		}

		if _, err := repo.Show(ctx, id, userid, role); err != nil {
			return err
		}

		tsid, err := repo.CheckRoleforCreateOrUpdate(ctx, role, userid, int(*data.SubjectId), data.TeacherId)
		if err != nil {
			return err
		}

		ent := &entity.Exams{
			NameExams:        data.NameExams,
			Dates:            date,
			StartLesson:      data.StartLesson,
			EndLesson:        data.EndLesson,
			ClassId:          data.ClassId,
			TeacherSubjectId: tsid,
			Model: helper.Models{
				UpdatedAt: time.Now(),
			},
		}
		return repo.Update(ctx, id, ent)
	})
}

func (r *RepoExams) DeleteExam(ctx context.Context, id, userid int, coderole string) error {
	return r.repo.Delete(ctx, id, userid, coderole)
}

func (r *RepoExams) ensureClass(ctx context.Context, repo repoexams.RepoExams, classID uint) error {
	ok, err := repo.ClassExists(ctx, classID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrClassNotFound
	}
	return nil
}

func validateSchedule(date, start, end string) error {
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return fmt.Errorf("%w: date must be YYYY-MM-DD", ErrInvalidSchedule)
	}
	s, err := time.Parse("15:04", start)
	if err != nil {
		return fmt.Errorf("%w: start_lesson must be HH:MM", ErrInvalidSchedule)
	}
	e, err := time.Parse("15:04", end)
	if err != nil {
		return fmt.Errorf("%w: end_lesson must be HH:MM", ErrInvalidSchedule)
	}
	if !e.After(s) {
		return fmt.Errorf("%w: end_lesson must be after start_lesson", ErrInvalidSchedule)
	}
	return nil
}