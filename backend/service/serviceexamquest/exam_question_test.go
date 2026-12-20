package serviceexamquest

import (
	"testing"

	"github.com/Zyprush18/Scorely/models/entity"
	"github.com/Zyprush18/Scorely/models/request"
	"github.com/Zyprush18/Scorely/models/response"
)

func TestBuildOptions(t *testing.T) {
	valid := &request.Exam_Questions{Options: []request.Option_Questions{
		{Option: "a", DescriptionOption: "one", IsCorrect: true},
		{Option: "B", DescriptionOption: "two"},
	}}
	opts, err := buildOptions(valid)
	if err != nil {
		t.Fatal(err)
	}
	if len(opts) != 2 || opts[0].Option != "A" || !opts[0].IsCorrect || opts[1].Option != "B" || opts[1].IsCorrect {
		t.Fatalf("unexpected options: %+v", opts)
	}

	dup := &request.Exam_Questions{Options: []request.Option_Questions{
		{Option: "A", DescriptionOption: "one", IsCorrect: true},
		{Option: "a", DescriptionOption: "two"},
	}}
	if _, err := buildOptions(dup); err != ErrDuplicateOption {
		t.Fatalf("expected duplicate error, got %v", err)
	}

	noCorrect := &request.Exam_Questions{Options: []request.Option_Questions{
		{Option: "A", DescriptionOption: "one"},
		{Option: "B", DescriptionOption: "two"},
	}}
	if _, err := buildOptions(noCorrect); err != ErrInvalidCorrectOption {
		t.Fatalf("expected correct-option error, got %v", err)
	}

	twoCorrect := &request.Exam_Questions{Options: []request.Option_Questions{
		{Option: "A", DescriptionOption: "one", IsCorrect: true},
		{Option: "B", DescriptionOption: "two", IsCorrect: true},
	}}
	if _, err := buildOptions(twoCorrect); err != ErrInvalidCorrectOption {
		t.Fatalf("expected correct-option error, got %v", err)
	}
}

func TestParseExamQuestMapsOptions(t *testing.T) {
	ent := entity.Exam_Questions{
		IdExamQuestion: 1,
		Question:       "2+2?",
		ExamId:         9,
		OptionQuestion: []entity.Option_Questions{{IdOptionQuestion: 1, Option: "A", DescriptionOption: "4", IsCorrect: true}, {IdOptionQuestion: 2, Option: "B", DescriptionOption: "5"}},
	}
	resp := response.ParseExamsQuest([]entity.Exam_Questions{ent})
	if len(resp) != 1 || len(resp[0].Options) != 2 {
		t.Fatalf("unexpected resp: %+v", resp)
	}
	if resp[0].Options[0].Option != "A" || !resp[0].Options[0].IsCorrect || resp[0].Options[1].Option != "B" || resp[0].Options[1].IsCorrect {
		t.Fatalf("unexpected options: %+v", resp[0].Options)
	}
}