package request

type StudentAnswer struct {
	ExamQuestionId uint   `json:"exam_question_id" validate:"required"`
	Option         string `json:"option" validate:"required,len=1"`
}

type SubmitExam struct {
	Answers []StudentAnswer `json:"answers" validate:"required,min=1,dive"`
}
