package response

import "time"

type StudentExam struct {
	IdExam      uint      `json:"id_exam"`
	NameExams   string    `json:"name_exam"`
	Dates       time.Time `json:"date"`
	StartLesson string    `json:"start_lesson"`
	EndLesson   string    `json:"end_lesson"`
	ClassId     uint      `json:"class_id"`
	Subject     string    `json:"subject"`
	Status      string    `json:"status,omitempty"`
	IsSubmitted bool      `json:"is_submitted"`
}

type StudentOption struct {
	Option            string `json:"option"`
	DescriptionOption string `json:"description_option"`
}

type StudentQuestion struct {
	IdExamQuestion uint            `json:"id_exam_question"`
	Question       string          `json:"question"`
	Options        []StudentOption `json:"options"`
}

type StudentExamDetail struct {
	StudentExam
	Questions []StudentQuestion `json:"questions"`
}

type SubmitResult struct {
	Score   float64 `json:"score"`
	Correct int     `json:"correct"`
	Total   int     `json:"total"`
}

type QuestionResult struct {
	IdExamQuestion uint   `json:"id_exam_question"`
	Question       string `json:"question"`
	SelectedOption string `json:"selected_option"`
	CorrectOption  string `json:"correct_option"`
	IsCorrect      bool   `json:"is_correct"`
}

type ExamResult struct {
	SubmitResult
	Answers []QuestionResult `json:"answers"`
}

type ExamResultRow struct {
	StudentId uint    `json:"student_id"`
	Name      string  `json:"name"`
	Nisn      string  `json:"nisn"`
	Score     float64 `json:"score"`
	Correct   int     `json:"correct"`
	Total     int     `json:"total"`
}
