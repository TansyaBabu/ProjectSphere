package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/aurex/projectsphere/backend/internal/apperr"
	"github.com/aurex/projectsphere/backend/internal/auth"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/middleware"
	"github.com/aurex/projectsphere/backend/internal/repository"
)

const maxJSON = 1 << 20

var (
	phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{5,}$`)
	slugPattern  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	codePattern  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*$`)
)

func init() {
	v := binding.Validator.Engine().(*validator.Validate)
	v.RegisterTagNameFunc(func(f reflect.StructField) string { return strings.Split(f.Tag.Get("json"), ",")[0] })
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	match := func(re *regexp.Regexp) validator.Func {
		return func(fl validator.FieldLevel) bool { return re.MatchString(fl.Field().String()) }
	}
	must(v.RegisterValidation("phone", match(phonePattern)))
	must(v.RegisterValidation("slug", match(slugPattern)))
	must(v.RegisterValidation("projectcode", match(codePattern)))
	must(v.RegisterValidation("password", func(fl validator.FieldLevel) bool { return auth.PasswordProblem(fl.Field().String()) == "" }))
}

// wrap lets handlers return errors; the Errors middleware renders them.
func wrap(fn func(*gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := fn(c); err != nil {
			_ = c.Error(err)
			c.Abort()
		}
	}
}

// bind reads a JSON body, trims its strings and validates it. Unknown fields
// are refused, so sending a tenant_id is an error and not silently ignored.
func bind(c *gin.Context, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxJSON))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		var date *dto.DateError
		var typ *json.UnmarshalTypeError
		switch {
		case errors.As(err, &tooBig):
			return err
		case errors.As(err, &date):
			return apperr.BadRequest(date.Error())
		case errors.As(err, &typ):
			return apperr.BadRequest(fmt.Sprintf("%s has the wrong type", typ.Field))
		case errors.Is(err, io.EOF):
			return apperr.BadRequest("The request body is empty")
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			return apperr.BadRequest("Unknown field " + strings.TrimPrefix(err.Error(), "json: unknown field "))
		}
		return apperr.BadRequest("The request body is not valid JSON")
	}
	trim(reflect.ValueOf(dst).Elem())
	err := binding.Validator.ValidateStruct(dst)
	var invalid validator.ValidationErrors
	if errors.As(err, &invalid) {
		fields := map[string]string{}
		for _, f := range invalid {
			fields[f.Field()] = message(f)
		}
		return apperr.Invalid(fields)
	}
	return err
}

// trim removes surrounding space from string fields, except passwords (tag trim:"no").
func trim(v reflect.Value) {
	for i := range v.NumField() {
		f := v.Field(i)
		switch {
		case f.Kind() == reflect.String && v.Type().Field(i).Tag.Get("trim") != "no":
			f.SetString(strings.TrimSpace(f.String()))
		case f.Kind() == reflect.Struct && v.Type().Field(i).Anonymous:
			trim(f)
		}
	}
}

func message(f validator.FieldError) string {
	switch f.Tag() {
	case "required":
		return "This is required"
	case "email":
		return "Enter a valid email address"
	case "min":
		if f.Kind() == reflect.String {
			return "Use at least " + f.Param() + " characters"
		}
		return "Must be " + f.Param() + " or more"
	case "max":
		if f.Kind() == reflect.String {
			return "Use at most " + f.Param() + " characters"
		}
		return "Must be " + f.Param() + " or less"
	case "oneof":
		return "Choose one of: " + strings.ReplaceAll(f.Param(), " ", ", ")
	case "password":
		return auth.PasswordProblem(fmt.Sprint(f.Value()))
	case "phone":
		return "Enter a valid phone number"
	case "slug":
		return "Use lower-case letters, numbers and single hyphens"
	case "projectcode":
		return "Start with a letter and use only letters and numbers"
	case "http_url":
		return "Enter a full address that starts with http:// or https://"
	}
	return "This value is not valid"
}

func me(c *gin.Context) auth.Principal {
	p, _ := middleware.Principal(c)
	return p
}

func id(c *gin.Context, name string) (uuid.UUID, error) {
	v, err := uuid.Parse(c.Param(name))
	if err != nil {
		return v, apperr.BadRequest(name + " must be a UUID")
	}
	return v, nil
}

// query collects the first problem while reading query parameters.
type query struct {
	c   *gin.Context
	err error
}

func (q *query) fail(format string, a ...any) {
	if q.err == nil {
		q.err = apperr.BadRequest(fmt.Sprintf(format, a...))
	}
}

func (q *query) text(name string) string {
	s := strings.TrimSpace(q.c.Query(name))
	if len([]rune(s)) > 100 {
		q.fail("%s can have at most 100 characters", name)
	}
	return s
}

func (q *query) number(name string, fallback, low, high int) int {
	s := q.c.Query(name)
	if s == "" {
		return fallback
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < low || n > high {
		q.fail("%s must be a number from %d to %d", name, low, high)
		return fallback
	}
	return n
}

func (q *query) oneOf(name string, allowed ...string) string {
	s := q.c.Query(name)
	if s == "" {
		return ""
	}
	for _, a := range allowed {
		if s == a {
			return s
		}
	}
	q.fail("%s must be one of: %s", name, strings.Join(allowed, ", "))
	return ""
}

func (q *query) uuid(name string) uuid.UUID {
	s := q.c.Query(name)
	if s == "" {
		return uuid.Nil
	}
	v, err := uuid.Parse(s)
	if err != nil {
		q.fail("%s must be a UUID", name)
	}
	return v
}

func (q *query) flag(name string) *bool {
	switch q.oneOf(name, "true", "false") {
	case "true":
		v := true
		return &v
	case "false":
		v := false
		return &v
	}
	return nil
}

func (q *query) is(name string) bool { v := q.flag(name); return v != nil && *v }

func (q *query) date(name string) *time.Time {
	s := q.c.Query(name)
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		q.fail("%s must look like 2026-01-31", name)
		return nil
	}
	return &t
}

// page reads page, page_size, sort and order. Without a sort, lists are newest first.
func (q *query) page(sorts ...string) repository.Page {
	p := repository.Page{Number: q.number("page", 1, 1, 100_000), Size: q.number("page_size", 20, 1, 100)}
	p.Sort = q.oneOf("sort", sorts...)
	p.Desc = q.oneOf("order", "asc", "desc") == "desc" || (p.Sort == "" && q.c.Query("order") == "")
	return p
}

func reply[T any](c *gin.Context, status int, body T, err error) error {
	if err != nil {
		return err
	}
	c.JSON(status, body)
	return nil
}

func done(c *gin.Context, err error) error {
	if err == nil {
		c.Status(http.StatusNoContent)
	}
	return err
}
