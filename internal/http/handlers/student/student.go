package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/codewithharshal/go-student-api/internal/storage"
	"github.com/codewithharshal/go-student-api/internal/types"
	"github.com/codewithharshal/go-student-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("creating a student")

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)
		// if body is empty then the error is EOF
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("body is empty")))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
		}

		// req validation
		if err := validator.New().Struct(student); err != nil {

			validateErrs := err.(validator.ValidationErrors)

			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErrs))

			return
		}

		id, err := storage.CreateStudent(
			student.Name,
			student.Email,
			student.Age,
		)
		slog.Info("User created successfully", slog.String("userId", fmt.Sprint(id)))

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": id})
	}
}

func GetbyId(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")
		slog.Info("Getting a student", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		student, err := storage.GetStudentById(intId)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, student)

	}
}

func GetList(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		slog.Info("getting all students")

		students, err := storage.GetStudents()
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}
		response.WriteJson(w, http.StatusOK, students)
	}
}

func Update(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Updating the student")
		idStr := r.PathValue("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			response.WriteJson(
				w,
				http.StatusBadRequest,
				response.GeneralError(fmt.Errorf("invalid student id")),
			)
			return
		}

		// fetch existing student first
		existing, err := storage.GetStudentById(int64(id))
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				response.WriteJson(
					w,
					http.StatusNotFound,
					response.GeneralError(fmt.Errorf("student with id %d not found", id)),
				)
				return
			}
			response.WriteJson(
				w,
				http.StatusInternalServerError,
				response.GeneralError(err),
			)
			return
		}

		var Updatestudent types.UpdateStudent
		err = json.NewDecoder(r.Body).Decode(&Updatestudent)

		if errors.Is(err, io.EOF) {
			response.WriteJson(
				w,
				http.StatusBadRequest,
				response.GeneralError(fmt.Errorf("body is empty")),
			)
			return
		}

		if err != nil {
			response.WriteJson(
				w,
				http.StatusBadRequest,
				response.GeneralError(err),
			)
			return
		}

		// override only the provided fields, keep existing values for nil fields
		name := existing.Name
		if Updatestudent.Name != nil {
			name = *Updatestudent.Name
		}
		email := existing.Email
		if Updatestudent.Email != nil {
			email = *Updatestudent.Email
		}
		age := existing.Age
		if Updatestudent.Age != nil {
			age = *Updatestudent.Age
		}

		updateStudent, err := storage.UpdateStudent(
			id,
			name,
			email,
			age,
		)

		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				response.WriteJson(
					w,
					http.StatusNotFound,
					response.GeneralError(err),
				)
				return
			}

			response.WriteJson(
				w,
				http.StatusInternalServerError,
				response.GeneralError(err),
			)
			return
		}

		slog.Info("Student update successfully", slog.Int("studentId", id))

		response.WriteJson(
			w,
			http.StatusOK,
			updateStudent,
		)
	}
}

func Delete(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idstr := r.PathValue("id")
		id, err := strconv.Atoi(idstr)
		if err != nil {
			response.WriteJson(
				w,
				http.StatusBadRequest,
				response.GeneralError(fmt.Errorf("invalid student id")),
			)
			return
		}

		err = storage.DeleteStudent(id)
		if err != nil {
			response.WriteJson(
				w,
				http.StatusNotFound,
				response.GeneralError(err),
			)
			return
		}

		response.WriteJson(
			w,
			http.StatusOK,
			map[string]string{
				"message": "student deleted successfully",
			},
		)
	}
}
