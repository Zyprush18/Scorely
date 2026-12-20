package serviceexamquest

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Zyprush18/Scorely/helper"
	"github.com/Zyprush18/Scorely/models/entity"
	"github.com/Zyprush18/Scorely/models/request"
	"github.com/Zyprush18/Scorely/models/response"
	"github.com/Zyprush18/Scorely/repository/repoexamquestions"
)

type ServiceExamQuest interface {
	GetAllExamQuest(ctx context.Context, Search, Sort, coderole string, Page, Perpage, user_id, idexam int) ([]response.Exam_Questions, int64, error)
	CreateExamQuest(ctx context.Context, data *request.Exam_Questions, userid, id_exam int, coderole string) error
	UpdateExamQuest(ctx context.Context, data *request.Exam_Questions, id, userid, id_exam int, coderole string) error
	DeleteExamQuest(ctx context.Context, id, userid, id_exam int, coderole string) error
	ShowExamQuest(ctx context.Context, id, user_id, exam_id int, coderole string) (*response.Exam_Questions, error)
}

func buildOptions(data *request.Exam_Questions) ([]entity.Option_Questions, error) {
	seen := map[string]bool{}
	correct := 0
	opts := make([]entity.Option_Questions, 0, len(data.Options))
	for _, o := range data.Options {
		letter := strings.ToUpper(strings.TrimSpace(o.Option))
		if seen[letter] {
			return nil, ErrDuplicateOption
		}
		seen[letter] = true
		if o.IsCorrect {
			correct++
		}
		opts = append(opts, entity.Option_Questions{
			Option:            letter,
			DescriptionOption: o.DescriptionOption,
			IsCorrect:         o.IsCorrect,
		})
	}
	if correct != 1 {
		return nil, ErrInvalidCorrectOption
	}
	return opts, nil
}

var ErrDuplicateOption = errors.New("duplicate option")
var ErrInvalidCorrectOption = errors.New("exactly one correct option is required")

type RepoExamQuest struct {
	repo repoexamquestions.RepoExamQuest
}

func ConnectRepo(r repoexamquestions.RepoExamQuest) ServiceExamQuest {
	return &RepoExamQuest{repo: r}
}

func (r *RepoExamQuest) GetAllExamQuest(ctx context.Context, Search, Sort, coderole string, Page, Perpage, user_id, idexam int) ([]response.Exam_Questions, int64, error) {
	if err := r.repo.VerifyExamAccess(ctx, user_id, idexam, coderole); err != nil {
		return nil, 0, err
	}
	entities, count, err := r.repo.GetAll(ctx, Search, Sort, coderole, Page, Perpage, user_id, idexam)
	if err != nil {
		return nil, 0, err
	}
	return response.ParseExamsQuest(entities), count, nil
}

func (r *RepoExamQuest) CreateExamQuest(ctx context.Context, data *request.Exam_Questions, userid, id_exam int, coderole string) error {
	if err := r.repo.VerifyExamAccess(ctx, userid, id_exam, coderole); err != nil {
		return err
	}

	opts, err := buildOptions(data)
	if err != nil {
		return err
	}

	ent := &entity.Exam_Questions{
		Question: data.Question,
		ExamId:   uint(id_exam),
		Model: helper.Models{
			CreatedAt: time.Now(),
		},
	}
	return r.repo.CreateWithOptions(ctx, ent, opts)
}

func (r *RepoExamQuest) UpdateExamQuest(ctx context.Context, data *request.Exam_Questions, id, userid, id_exam int, coderole string) error {
	if _, err := r.repo.Show(ctx, id, userid, id_exam, coderole); err != nil {
		return err
	}

	opts, err := buildOptions(data)
	if err != nil {
		return err
	}

	ent := &entity.Exam_Questions{
		Question: data.Question,
		Model: helper.Models{
			UpdatedAt: time.Now(),
		},
	}
	return r.repo.Update(ctx, id, ent, opts)
}

func (r *RepoExamQuest) DeleteExamQuest(ctx context.Context, id, userid, id_exam int, coderole string) error {
	if _, err := r.repo.Show(ctx, id, userid, id_exam, coderole); err != nil {
		return err
	}
	return r.repo.Delete(ctx, id)
}

func (r *RepoExamQuest) ShowExamQuest(ctx context.Context, id, user_id, exam_id int, coderole string) (*response.Exam_Questions, error) {
	ent, err := r.repo.Show(ctx, id, user_id, exam_id, coderole)
	if err != nil {
		return nil, err
	}
	resp := response.MapExamQuest(ent)
	return &resp, nil
}