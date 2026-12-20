package studentexam

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/Zyprush18/Scorely/models/entity"
	"github.com/Zyprush18/Scorely/models/request"
	"github.com/Zyprush18/Scorely/models/response"
	"github.com/Zyprush18/Scorely/repository/repoexams"
	"github.com/Zyprush18/Scorely/repository/repostudentexam"
)

type ServiceStudentExam interface {
	ListExams(ctx context.Context, userID int, search, sort string, page, perpage int) ([]response.StudentExam, int64, error)
	ShowExam(ctx context.Context, userID, examID int) (*response.StudentExamDetail, error)
	Submit(ctx context.Context, userID, examID int, data *request.SubmitExam) (*response.SubmitResult, error)
	Result(ctx context.Context, userID, examID int) (*response.ExamResult, error)
	ExamResults(ctx context.Context, examID, userID int, role string) ([]response.ExamResultRow, error)
}

type Service struct {
	repo     repostudentexam.RepoStudentExam
	examRepo repoexams.RepoExams
	now      func() time.Time
}

func ConnectRepo(r repostudentexam.RepoStudentExam, e repoexams.RepoExams) ServiceStudentExam {
	return &Service{repo: r, examRepo: e, now: time.Now}
}

func (s *Service) ListExams(ctx context.Context, userID int, search, sort string, page, perpage int) ([]response.StudentExam, int64, error) {
	student, err := s.repo.FindStudentByUserID(ctx, userID)
	if err != nil {
		return nil, 0, err
	}

	exams, count, err := s.repo.ListExams(ctx, int(student.ClassId), search, sort, page, perpage)
	if err != nil {
		return nil, 0, err
	}
	submitted, err := s.repo.SubmittedExamIDs(ctx, int(student.IdStudent))
	if err != nil {
		return nil, 0, err
	}

	result := make([]response.StudentExam, len(exams))
	for i, v := range exams {
		status, _ := examStatus(v, s.now())
		result[i] = response.StudentExam{
			IdExam:      v.IdExam,
			NameExams:   v.NameExams,
			Dates:       v.Dates,
			StartLesson: v.StartLesson,
			EndLesson:   v.EndLesson,
			ClassId:     v.ClassId,
			Subject:     subjectName(v),
			Status:      status,
			IsSubmitted: submitted[v.IdExam],
		}
	}
	return result, count, nil
}

func (s *Service) ShowExam(ctx context.Context, userID, examID int) (*response.StudentExamDetail, error) {
	student, exam, err := s.loadExam(ctx, userID, examID)
	if err != nil {
		return nil, err
	}
	if _, err := ensureActive(*exam, s.now()); err != nil {
		return nil, err
	}
	submitted, err := s.repo.HasSubmitted(ctx, int(student.IdStudent), examID)
	if err != nil {
		return nil, err
	}
	if submitted {
		return nil, repostudentexam.ErrAlreadySubmitted
	}

	status, _ := examStatus(*exam, s.now())
	detail := &response.StudentExamDetail{
		StudentExam: response.StudentExam{
			IdExam:      exam.IdExam,
			NameExams:   exam.NameExams,
			Dates:       exam.Dates,
			StartLesson: exam.StartLesson,
			EndLesson:   exam.EndLesson,
			ClassId:     exam.ClassId,
			Subject:     subjectName(*exam),
			Status:      status,
			IsSubmitted: false,
		},
		Questions: make([]response.StudentQuestion, len(exam.ExamQuestion)),
	}

	for i, q := range exam.ExamQuestion {
		opts := make([]response.StudentOption, len(q.OptionQuestion))
		for j, o := range q.OptionQuestion {
			opts[j] = response.StudentOption{Option: o.Option, DescriptionOption: o.DescriptionOption}
		}
		detail.Questions[i] = response.StudentQuestion{IdExamQuestion: q.IdExamQuestion, Question: q.Question, Options: opts}
	}
	return detail, nil
}

func (s *Service) Submit(ctx context.Context, userID, examID int, data *request.SubmitExam) (*response.SubmitResult, error) {
	student, exam, err := s.loadExam(ctx, userID, examID)
	if err != nil {
		return nil, err
	}
	if _, err := ensureActive(*exam, s.now()); err != nil {
		return nil, err
	}
	if len(exam.ExamQuestion) == 0 {
		return nil, repostudentexam.ErrExamNoQuestions
	}

	submitted, err := s.repo.HasSubmitted(ctx, int(student.IdStudent), examID)
	if err != nil {
		return nil, err
	}
	if submitted {
		return nil, repostudentexam.ErrAlreadySubmitted
	}

	if len(data.Answers) != len(exam.ExamQuestion) {
		return nil, repostudentexam.ErrAnswerMismatch
	}

	byQuestion := map[uint]entity.Exam_Questions{}
	for _, q := range exam.ExamQuestion {
		byQuestion[q.IdExamQuestion] = q
	}

	answers := make([]entity.Answer_Questions, 0, len(data.Answers))
	correct := 0
	for _, a := range data.Answers {
		question, ok := byQuestion[a.ExamQuestionId]
		if !ok {
			return nil, repostudentexam.ErrAnswerMismatch
		}
		delete(byQuestion, a.ExamQuestionId)

		selected := strings.ToUpper(strings.TrimSpace(a.Option))
		valid := false
		isCorrect := false
		for _, o := range question.OptionQuestion {
			if strings.EqualFold(o.Option, selected) {
				valid = true
				isCorrect = o.IsCorrect
				break
			}
		}
		if !valid {
			return nil, repostudentexam.ErrInvalidOption
		}
		if isCorrect {
			correct++
		}

		answers = append(answers, entity.Answer_Questions{Option: selected, IsCorrect: isCorrect, StudentId: student.IdStudent, ExamId: uint(examID), ExamQuestionId: a.ExamQuestionId})
	}
	if len(byQuestion) != 0 {
		return nil, repostudentexam.ErrAnswerMismatch
	}

	if err := s.repo.Submit(ctx, answers); err != nil {
		return nil, err
	}

	total := len(exam.ExamQuestion)
	return &response.SubmitResult{Score: score(correct, total), Correct: correct, Total: total}, nil
}

func (s *Service) Result(ctx context.Context, userID, examID int) (*response.ExamResult, error) {
	student, exam, err := s.loadExam(ctx, userID, examID)
	if err != nil {
		return nil, err
	}

	answers, err := s.repo.AnswersByStudent(ctx, int(student.IdStudent), examID)
	if err != nil {
		return nil, err
	}
	if len(answers) == 0 {
		return nil, repostudentexam.ErrNotSubmitted
	}

	byQuestion := map[uint]entity.Answer_Questions{}
	for _, a := range answers {
		byQuestion[a.ExamQuestionId] = a
	}

	result := &response.ExamResult{Answers: make([]response.QuestionResult, 0, len(exam.ExamQuestion))}
	for _, q := range exam.ExamQuestion {
		correctOption := ""
		for _, o := range q.OptionQuestion {
			if o.IsCorrect {
				correctOption = o.Option
				break
			}
		}
		a := byQuestion[q.IdExamQuestion]
		result.Answers = append(result.Answers, response.QuestionResult{IdExamQuestion: q.IdExamQuestion, Question: q.Question, SelectedOption: a.Option, CorrectOption: correctOption, IsCorrect: a.IsCorrect})
		if a.IsCorrect {
			result.Correct++
		}
	}
	result.Total = len(exam.ExamQuestion)
	result.Score = score(result.Correct, result.Total)
	return result, nil
}

func (s *Service) ExamResults(ctx context.Context, examID, userID int, role string) ([]response.ExamResultRow, error) {
	if _, err := s.examRepo.Show(ctx, examID, userID, role); err != nil {
		return nil, err
	}

	total, err := s.repo.CountQuestions(ctx, examID)
	if err != nil {
		return nil, err
	}

	answers, err := s.repo.AnswersByExam(ctx, examID)
	if err != nil {
		return nil, err
	}

	type agg struct {
		student entity.Students
		correct int
	}
	byStudent := map[uint]*agg{}
	order := []uint{}
	for _, a := range answers {
		item, ok := byStudent[a.StudentId]
		if !ok {
			item = &agg{}
			if a.Student != nil {
				item.student = *a.Student
			}
			byStudent[a.StudentId] = item
			order = append(order, a.StudentId)
		}
		if a.IsCorrect {
			item.correct++
		}
	}

	rows := make([]response.ExamResultRow, 0, len(order))
	for _, id := range order {
		item := byStudent[id]
		rows = append(rows, response.ExamResultRow{StudentId: item.student.IdStudent, Name: item.student.Name, Nisn: item.student.Nisn, Score: score(item.correct, total), Correct: item.correct, Total: total})
	}
	return rows, nil
}

func (s *Service) loadExam(ctx context.Context, userID, examID int) (*entity.Students, *entity.Exams, error) {
	student, err := s.repo.FindStudentByUserID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	exam, err := s.repo.ShowExam(ctx, examID, int(student.ClassId))
	if err != nil {
		return nil, nil, err
	}
	return student, exam, nil
}

func subjectName(v entity.Exams) string {
	if v.TeacherSubject == nil {
		return ""
	}
	return v.TeacherSubject.Subject.NameSubject
}

func score(correct, total int) float64 {
	if total == 0 {
		return 0
	}
	return math.Round(float64(correct)/float64(total)*10000) / 100
}

func examStatus(exam entity.Exams, now time.Time) (string, error) {
	start, end, err := examWindow(exam)
	if err != nil {
		return "invalid", err
	}
	switch {
	case now.Before(start):
		return "upcoming", nil
	case now.After(end):
		return "ended", nil
	default:
		return "ongoing", nil
	}
}

func ensureActive(exam entity.Exams, now time.Time) (string, error) {
	status, err := examStatus(exam, now)
	if err != nil {
		return "", repostudentexam.ErrExamNotActive
	}
	if status != "ongoing" {
		return status, repostudentexam.ErrExamNotActive
	}
	return status, nil
}

func examWindow(exam entity.Exams) (time.Time, time.Time, error) {
	startClock, err := time.Parse("15:04", exam.StartLesson)
	if err != nil {
		startClock, err = time.Parse("15:04:05", exam.StartLesson)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	endClock, err := time.Parse("15:04", exam.EndLesson)
	if err != nil {
		endClock, err = time.Parse("15:04:05", exam.EndLesson)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	y, m, d := exam.Dates.Date()
	loc := time.Local
	start := time.Date(y, m, d, startClock.Hour(), startClock.Minute(), 0, 0, loc)
	end := time.Date(y, m, d, endClock.Hour(), endClock.Minute(), 0, 0, loc)
	if !end.After(start) {
		return time.Time{}, time.Time{}, repostudentexam.ErrExamNotActive
	}
	return start, end, nil
}