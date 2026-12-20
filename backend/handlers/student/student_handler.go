package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Zyprush18/Scorely/helper"
	"github.com/Zyprush18/Scorely/models/request"
	"github.com/Zyprush18/Scorely/service/servicestudent"
	"gorm.io/gorm"
)

type HandlerStudent struct {
	service servicestudent.ServiceStudent
	log helper.Loggers
}

func NewHandlerStudent(s servicestudent.ServiceStudent,l helper.Loggers) HandlerStudent  {
	return  HandlerStudent{service: s, log: l}
}

// GetAll godoc
// @Summary      List students (admin)
// @Tags         Student
// @Security     BearerAuth
// @Produce      json
// @Param        page     query  int     false  "Page"
// @Param        perpage  query  int     false  "Per page"
// @Param        search   query  string  false  "Search"
// @Param        sort     query  string  false  "asc|desc"
// @Success      200  {object}  helper.Messages
// @Router       /api/student [get]
func (h *HandlerStudent) GetAll(w http.ResponseWriter,r *http.Request) {
	if r.Method != helper.Gets {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message: "Only Get Method Is Allowed",
			Errors: "Method Not Allowed",
		})
		return
	}

	page,perpage,sort,search,err:=helper.QueryParam(r,10)
	if err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message: "Invalid Format Query Params",
			Errors: "Bad Request",
		})
		return
	}

	ctx, cancel := helper.Ctxtimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, count, err:= h.service.GetAllStudent(ctx,search,sort,page,perpage)
	if err != nil {
		h.log.Logfile(err.Error())
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.InternalServError,
			Message: "Something Went Wrong",
			Errors: "Internal Server Error",
		})
		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code: helper.Success,
		Message: "Success",
		Data: resp,
		Pagination: helper.Paginations(page,perpage,int(count), r.URL.Path),
	})
}

// Create godoc
// @Summary      Create student (admin)
// @Tags         Student
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body  request.Students  true  "Student payload"
// @Success      201  {object}  helper.Messages
// @Router       /api/student/add [post]
func (h *HandlerStudent) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != helper.Post {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message: "Only Post Method Allowed",
			Errors: "Method Not Allowed",
		})
		return
	}

	studentreq := new(request.Students)
	if err := json.NewDecoder(r.Body).Decode(&studentreq); err != nil {
		h.log.Logfile(err.Error())
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message: "Body Request Is Missing",
			Errors: "Bad Request",
		})
		return
	}

	if err:= helper.ValidateForm(studentreq); err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.UnprocessbleEntity,
			Message: "Failed Validation",
			Errors: err.Error(),
		})
		return
	}


	ctx, cancel := helper.Ctxtimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.service.CreateStudent(ctx, studentreq); err != nil {
		if errors.Is(err, servicestudent.ErrClassNotFound) {
			helper.ReturnResponse(w, helper.Messages{Http_code: helper.UnprocessbleEntity, Message: "Failed Validation", Errors: "class_id not found"})
			return
		}
		if helper.IsDuplicateEntryError(err) {
			helper.ReturnResponse(w, helper.Messages{Http_code: helper.Conflict, Message: "Nisn Or Phone Is Exist", Errors: "Conflict"})
			return
		}

		h.log.Logfile(err.Error())
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.InternalServError,
			Message: "Something Went Wrong",
			Errors: "Internal Server Error",
		})
		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code: helper.Success,
		Message: "Success Create New Student",
	})
}

// Show godoc
// @Summary      Show student (admin)
// @Tags         Student
// @Security     BearerAuth
// @Produce      json
// @Param        id  path  int  true  "Student ID"
// @Success      200  {object}  helper.Messages
// @Router       /api/student/{id} [get]
func (h *HandlerStudent) Show(w http.ResponseWriter, r *http.Request)  {
	if r.Method != helper.Gets {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message: "Only Get Method Is Allowed",
			Errors: "Method Not Allowed",
		})
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message: "Invalid Params Id Format",
			Errors: "Bad Request",
		})
		return
	}

	ctx, cancel := helper.Ctxtimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := h.service.ShowStudent(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.ReturnResponse(w, helper.Messages{
				Http_code: helper.Notfound,
				Message: fmt.Sprintf("Not Found Data Id: %d", id),
				Errors: "Not Found",
			})
			return
		}

		h.log.Logfile(err.Error())
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.InternalServError,
			Message: "Something Went Wrong",
			Errors: "Internal Server Error",
		})
		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code: helper.Success,
		Message: "Success",
		Data: resp,
	})
}

// Update godoc
// @Summary      Update student (admin)
// @Tags         Student
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path  int               true  "Student ID"
// @Param        body  body  request.Students  true  "Student payload"
// @Success      200  {object}  helper.Messages
// @Router       /api/student/{id}/update [put]
func (h *HandlerStudent) Update(w http.ResponseWriter,r *http.Request) {
	if r.Method != helper.Put {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message: "Only Put Method Is Allowed",
			Errors: "Method Not Allowed",
		})
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message: "Invalid Format Id Params",
			Errors: "Bad Request",
		})
		return
	}

	datareq := new(request.Students)
	if err := json.NewDecoder(r.Body).Decode(&datareq); err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message: "Body Request Is Missing",
			Errors: "Bad Request",
		})

		return
	}

	if err := helper.ValidateForm(datareq); err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.UnprocessbleEntity,
			Message: "Failed Validation",
			Errors:  err.Error(),
		})
		return
	}

	ctx, cancel := helper.Ctxtimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err:= h.service.UpdateStudent(ctx, id, datareq);err != nil {
		if errors.Is(err, servicestudent.ErrClassNotFound) {
			helper.ReturnResponse(w, helper.Messages{Http_code: helper.UnprocessbleEntity, Message: "Failed Validation", Errors: "class_id not found"})
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.ReturnResponse(w, helper.Messages{Http_code: helper.Notfound, Message: fmt.Sprintf("Not Found Id: %d", id), Errors: "Not Found"})
			return
		}
		if helper.IsDuplicateEntryError(err) {
			helper.ReturnResponse(w, helper.Messages{
				Http_code: helper.Conflict,
				Message: "Nisn Or Phone Is Exists",
				Errors: "Conflict",
			})
			return
		}

		h.log.Logfile(err.Error())
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.InternalServError,
			Message: "Something Went Wrong",
			Errors: "Internal Server Error",
		})

		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code: helper.Success,
		Message: "Success Update Students",
	})
}

// Delete godoc
// @Summary      Delete student (admin)
// @Tags         Student
// @Security     BearerAuth
// @Produce      json
// @Param        id  path  int  true  "Student ID"
// @Success      200  {object}  helper.Messages
// @Router       /api/student/{id}/delete [delete]
func (h *HandlerStudent) Delete(w http.ResponseWriter,r *http.Request)  {
	if r.Method != helper.Delete {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.MethodNotAllowed,
			Message: "Only Delete Method Is Allowed",
			Errors: "Method Not Allowed",
		})
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.BadRequest,
			Message: "Invalid Format Id Params",
			Errors: "Bad Request",
		})
		return
	}

	ctx, cancel := helper.Ctxtimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteStudent(ctx, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.ReturnResponse(w, helper.Messages{
				Http_code: helper.Notfound,
				Message: fmt.Sprintf("Not Found Id: %d", id),
				Errors: "Not Found",
			})
			return
		}

		h.log.Logfile(err.Error())
		helper.ReturnResponse(w, helper.Messages{
			Http_code: helper.InternalServError,
			Message: "Something Went Wrong",
			Errors: "Internal Server Error",
		})

		return
	}

	helper.ReturnResponse(w, helper.Messages{
		Http_code: helper.Success,
		Message: "Success Delete Student",
	})
}
// Profile godoc
// @Summary      My profile (student)
// @Tags         Student
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  helper.Messages
// @Router       /api/me/profile [get]
func (h *HandlerStudent) Profile(w http.ResponseWriter, r *http.Request) {
	if r.Method != helper.Gets {
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.MethodNotAllowed, Message: "Only Get Method Is Allowed", Errors: "Method Not Allowed"})
		return
	}
	userID := r.Context().Value(helper.KeyUserID).(int)
	ctx, cancel := helper.Ctxtimeout(r.Context(), 5*time.Second)
	defer cancel()
	resp, err := h.service.ShowProfile(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.ReturnResponse(w, helper.Messages{Http_code: helper.Notfound, Message: "Student profile not found", Errors: "Not Found"})
			return
		}
		h.log.Logfile(err.Error())
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.InternalServError, Message: "Something Went Wrong", Errors: "Internal Server Error"})
		return
	}
	helper.ReturnResponse(w, helper.Messages{Http_code: helper.Success, Message: "Success", Data: resp})
}

// UpdateProfile godoc
// @Summary      Update my profile (student)
// @Tags         Student
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body  request.Students  true  "Profile payload"
// @Success      200  {object}  helper.Messages
// @Router       /api/me/profile/update [put]
func (h *HandlerStudent) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != helper.Put {
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.MethodNotAllowed, Message: "Only Put Method Is Allowed", Errors: "Method Not Allowed"})
		return
	}
	datareq := new(request.Students)
	if err := json.NewDecoder(r.Body).Decode(&datareq); err != nil {
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.BadRequest, Message: "Body Request Is Missing", Errors: "Bad Request"})
		return
	}
	if err := helper.ValidateForm(datareq); err != nil {
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.UnprocessbleEntity, Message: "Failed Validation", Errors: err.Error()})
		return
	}
	userID := r.Context().Value(helper.KeyUserID).(int)
	ctx, cancel := helper.Ctxtimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := h.service.UpdateProfile(ctx, userID, datareq); err != nil {
		if errors.Is(err, servicestudent.ErrClassNotFound) {
			helper.ReturnResponse(w, helper.Messages{Http_code: helper.UnprocessbleEntity, Message: "Failed Validation", Errors: "class_id not found"})
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.ReturnResponse(w, helper.Messages{Http_code: helper.Notfound, Message: "Student profile not found", Errors: "Not Found"})
			return
		}
		if helper.IsDuplicateEntryError(err) {
			helper.ReturnResponse(w, helper.Messages{Http_code: helper.Conflict, Message: "Nisn Or Phone Is Exists", Errors: "Conflict"})
			return
		}
		h.log.Logfile(err.Error())
		helper.ReturnResponse(w, helper.Messages{Http_code: helper.InternalServError, Message: "Something Went Wrong", Errors: "Internal Server Error"})
		return
	}
	helper.ReturnResponse(w, helper.Messages{Http_code: helper.Success, Message: "Success Update Profile"})
}
