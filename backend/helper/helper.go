package helper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	Success int = http.StatusOK
	Created int    = http.StatusCreated
	BadRequest int        = http.StatusBadRequest
	Notfound      int     = http.StatusNotFound
	Conflict         int  = http.StatusConflict
	Forbidden          int= http.StatusForbidden
	UnprocessbleEntity int= http.StatusUnprocessableEntity
	Unauthorized       int= http.StatusUnauthorized
	TooManyRequests    int= http.StatusTooManyRequests
	MethodNotAllowed   int= http.StatusMethodNotAllowed
	Timeout			   int= http.StatusRequestTimeout
	Cancel 			   int= http.StatusServiceUnavailable
	InternalServError  int= http.StatusInternalServerError
)

const (
	Gets   = http.MethodGet
	Post   = http.MethodPost
	Put    = http.MethodPut
	Delete = http.MethodDelete
)

// custom type for middleware
type ctxKey string

const KeyUserID ctxKey = "id_teacher"
const KeyCodeRole ctxKey = "role_code"
const KeyTokenID ctxKey = "token_id"

// struct message
type Messages struct {
	Http_code  int    `json:"-"`
	Message    string `json:"message,omitempty"`
	Data       any    `json:"data,omitempty"`
	Token      string `json:"token,omitempty"`
	Errors     string `json:"error,omitempty"`
	Fields     any    `json:"field,omitempty"`
	Pagination *Pag   `json:"pagination,omitempty"`
}

type Pag struct {
	Page      int    `json:"page"`
	TotalData int    `json:"total_data"`
	PerPage   int64  `json:"perpage"`
	Totalpage int    `json:"total_page"`
	Prev      string `json:"prev"`
	Next      string `json:"next"`
}

type Models struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at,omitempty" gorm:"default:null"`
}

type Loggers interface {
	Logfile(logs string)
}

type Logger struct {
	path string
}

func NewLogger(pathfile string) Loggers {
	return Logger{path: pathfile}
}

func (l Logger) Logfile(logs string) {
	file, err := os.OpenFile(l.path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("Failed Open file: %v", err)
		return
	}

	defer file.Close()

	if _, err := file.WriteString(logs + "\n"); err != nil {
		log.Printf("Failed to Add log: %v", err)
	}
}

func ValidateForm(data interface{}) error {
	validate := validator.New()

	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.Split(field.Tag.Get("json"), ",")[0]
		if name == "-" {
			return ""
		}

		return name
	})

	if err := validate.Struct(data); err != nil {
		var validateerr validator.ValidationErrors
		if errors.As(err, &validateerr) {
			for _, v := range validateerr {
				return errors.New(v.Field() + " is " + v.Tag() + " " + v.Param())
			}
		}
	}

	return nil
}

func IsDuplicateEntryError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		if mysqlErr.Number == 1062 {
			return true
		}
	}
	return false
}

func QueryParam(r *http.Request, defaultPerpage int) (page, perpage int, sort, search string, err error) {
	search = r.URL.Query().Get("search")
	p := r.URL.Query().Get("page")
	page = 1
	if p != "" {
		page, err = strconv.Atoi(p)
		if err != nil {
			return 0, 0, "", "", err
		}
	}
	if page < 1 {
		page = 1
	}

	perpage = defaultPerpage
	if pp := r.URL.Query().Get("perpage"); pp != "" {
		perpage, err = strconv.Atoi(pp)
		if err != nil || perpage < 1 {
			return 0, 0, "", "", errors.New("invalid perpage")
		}
		if perpage > 100 {
			perpage = 100
		}
	}

	sort = r.URL.Query().Get("sort")
	if sort != "asc" && sort != "desc" {
		sort = "asc"
	}

	return page, perpage, sort, search, nil
}

func Paginations(page, perpage, count int, path string) *Pag {
	var next int
	prev := page - 1
	if prev <= 0 {
		prev = 0
	}
	totalpage := int(math.Ceil(float64(count) / float64(perpage)))
	if totalpage < 1 {
		totalpage = 1
	}
	if page < totalpage {
		next = page + 1
	}

	base := "/role"
	if path != "" {
		base = path
	}

	prevURL := ""
	if prev > 0 {
		prevURL = fmt.Sprintf("%s?page=%d", base, prev)
	}
	nextURL := ""
	if next > 0 {
		nextURL = fmt.Sprintf("%s?page=%d", base, next)
	}

	return &Pag{
		Page:      page,
		TotalData: int(count),
		PerPage:   int64(perpage),
		Totalpage: totalpage,
		Prev:      prevURL,
		Next:      nextURL,
	}
}

func HashingPassword(password string) (string, error) {
	passhash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(passhash), nil
}

var ErrInvalidPassword = errors.New("invalid_pw")
var ErrTooManyAttempts = errors.New("too_many_attempts")

func DecryptPassword(passhash, passreq string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(passhash), []byte(passreq)); err != nil {
		return ErrInvalidPassword
	}

	return nil
}

func ClientIP(r *http.Request) string {
	if os.Getenv("TRUSTED_PROXY") == "true" {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			return strings.TrimSpace(strings.Split(xff, ",")[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func Ctxtimeout(ctx context.Context, duration time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, duration)
}

func ReturnResponse(w http.ResponseWriter, Msg Messages) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(Msg.Http_code)
	json.NewEncoder(w).Encode(Msg)
}
