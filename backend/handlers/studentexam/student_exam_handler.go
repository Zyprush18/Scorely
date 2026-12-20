package studentexam

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Zyprush18/Scorely/helper"
	"github.com/Zyprush18/Scorely/models/request"
	"github.com/Zyprush18/Scorely/repository/repostudentexam"
	"github.com/Zyprush18/Scorely/service/studentexam"
	"gorm.io/gorm"
)

type HandlerStudentExam struct {
	service studentexam.ServiceStudentExam
	logg    helper.Loggers
}

func ConnectService(s studentexam.ServiceStudentExam, l helper.Loggers) HandlerStudentExam {
	return HandlerStudentExam{service: s, logg: l}
}

// GetAll godoc
// @Summary      List my exams (student)
// @Tags         StudentExam
// @Security     BearerAuth
// @Produce      json
// @Param        page     query  int     false  "Page"
// @Param        perpage  query  int     false  "Per page"
// @Param        search   query  string  false  "Search"
// @Param        sort     query  string  false  "asc|desc"
// @Success      200  {object}  helper.Messages
// @Router       /api/me/exam [get]
func (h *HandlerStudentExam) GetAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != helper.Gets {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message:   "Only Get Method Is Allowed",
			Errors:    "Method Not Allowed",
		})
		return
	}

	page, perpage, sort, search, err := helper.QueryParam(r, 10)
	if err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message:   "Invalid Query Params Format",
			Errors:    "Bad Request",
		})
		return
	}

	userid := r.Context().Value(helper.KeyUserID).(int)

	ctx, cancel := helper.Ctxtimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, count, err := h.service.ListExams(ctx, userid, search, sort, page, perpage)
	if err != nil {
		h.respondError(w, err)
		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code:  helper.Success,
		Message:    "Success",
		Data:       resp,
		Pagination: helper.Paginations(page, perpage, int(count), r.URL.Path),
	})
}

// Show godoc
// @Summary      Show exam for student
// @Tags         StudentExam
// @Security     BearerAuth
// @Produce      json
// @Param        id  path  int  true  "Exam ID"
// @Success      200  {object}  helper.Messages
// @Failure      404  {object}  helper.Messages
// @Failure      422  {object}  helper.Messages
// @Router       /api/me/exam/{id} [get]
func (h *HandlerStudentExam) Show(w http.ResponseWriter, r *http.Request) {
	if r.Method != helper.Gets {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message:   "Only Get Method Is Allowed",
			Errors:    "Method Not Allowed",
		})
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message:   "Invalid Id Format",
			Errors:    "Bad Request",
		})
		return
	}

	userid := r.Context().Value(helper.KeyUserID).(int)

	ctx, cancel := helper.Ctxtimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := h.service.ShowExam(ctx, userid, id)
	if err != nil {
		h.respondError(w, err)
		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code: helper.Success,
		Message:   "Success",
		Data:      resp,
	})
}

// Submit godoc
// @Summary      Submit exam answers
// @Tags         StudentExam
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path  int                 true  "Exam ID"
// @Param        body  body  request.SubmitExam  true  "Answers"
// @Success      201  {object}  helper.Messages
// @Failure      409  {object}  helper.Messages
// @Failure      422  {object}  helper.Messages
// @Router       /api/me/exam/{id}/submit [post]
func (h *HandlerStudentExam) Submit(w http.ResponseWriter, r *http.Request) {
	if r.Method != helper.Post {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message:   "Only Post Method Is Allowed",
			Errors:    "Method Not Allowed",
		})
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message:   "Invalid Id Format",
			Errors:    "Bad Request",
		})
		return
	}

	data := new(request.SubmitExam)
	if json.NewDecoder(r.Body).Decode(data) != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message:   "Body Request Is Missing",
			Errors:    "Bad Request",
		})
		return
	}

	if err := helper.ValidateForm(data); err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.UnprocessbleEntity,
			Message:   "Failed Validation",
			Errors:    err.Error(),
		})
		return
	}

	userid := r.Context().Value(helper.KeyUserID).(int)

	ctx, cancel := helper.Ctxtimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.service.Submit(ctx, userid, id, data)
	if err != nil {
		h.respondError(w, err)
		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code: helper.Created,
		Message:   "Success Submit Exam",
		Data:      resp,
	})
}

// Result godoc
// @Summary      My exam result
// @Tags         StudentExam
// @Security     BearerAuth
// @Produce      json
// @Param        id  path  int  true  "Exam ID"
// @Success      200  {object}  helper.Messages
// @Failure      404  {object}  helper.Messages
// @Router       /api/me/exam/{id}/result [get]
func (h *HandlerStudentExam) Result(w http.ResponseWriter, r *http.Request) {
	if r.Method != helper.Gets {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message:   "Only Get Method Is Allowed",
			Errors:    "Method Not Allowed",
		})
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message:   "Invalid Id Format",
			Errors:    "Bad Request",
		})
		return
	}

	userid := r.Context().Value(helper.KeyUserID).(int)

	ctx, cancel := helper.Ctxtimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := h.service.Result(ctx, userid, id)
	if err != nil {
		h.respondError(w, err)
		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code: helper.Success,
		Message:   "Success",
		Data:      resp,
	})
}

// ExamResults godoc
// @Summary      Exam results recap (admin/teacher)
// @Tags         Exam
// @Security     BearerAuth
// @Produce      json
// @Param        id  path  int  true  "Exam ID"
// @Success      200  {object}  helper.Messages
// @Failure      404  {object}  helper.Messages
// @Router       /api/exam/{id}/results [get]
func (h *HandlerStudentExam) ExamResults(w http.ResponseWriter, r *http.Request) {
	if r.Method != helper.Gets {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message:   "Only Get Method Is Allowed",
			Errors:    "Method Not Allowed",
		})
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message:   "Invalid Id Format",
			Errors:    "Bad Request",
		})
		return
	}

	userid := r.Context().Value(helper.KeyUserID).(int)
	role := r.Context().Value(helper.KeyCodeRole).(string)

	ctx, cancel := helper.Ctxtimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := h.service.ExamResults(ctx, id, userid, role)
	if err != nil {
		h.respondError(w, err)
		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code: helper.Success,
		Message:   "Success",
		Data:      resp,
	})
}

func (h *HandlerStudentExam) respondError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.Notfound, Message: "Not Found", Errors: "Not Found"})
	case errors.Is(err, repostudentexam.ErrAlreadySubmitted) || helper.IsDuplicateEntryError(err):
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.Conflict, Message: "Exam Already Submitted", Errors: "Conflict"})
	case errors.Is(err, repostudentexam.ErrNotSubmitted):
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.Notfound, Message: "Exam Not Submitted Yet", Errors: "Not Found"})
	case errors.Is(err, repostudentexam.ErrExamNotActive):
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.UnprocessbleEntity, Message: "Exam Is Not Active", Errors: err.Error()})
	case errors.Is(err, repostudentexam.ErrExamNoQuestions):
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.UnprocessbleEntity, Message: "Exam Has No Questions", Errors: err.Error()})
	case errors.Is(err, repostudentexam.ErrAnswerMismatch), errors.Is(err, repostudentexam.ErrInvalidOption):
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.UnprocessbleEntity, Message: "Failed Validation", Errors: err.Error()})
	default:
		h.logg.Logfile(err.Error())
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.InternalServError, Message: "Something Went Wrong", Errors: "Internal Server Error"})
	}
}
