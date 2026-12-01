package User

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type UserSchema struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

type UserPostPut struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func SendJSON(w http.ResponseWriter, resp Response, status int) {
	w.Header().Set("Content-Type", "application/json")

	data, err := json.Marshal(resp)

	if err != nil {
		slog.Error("error ao faazer marshal de json", "error", err)
		SendJSON(w, Response{Error: "something went wrong"}, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("erro ao enviar resposta: ", "error", err)
		return
	}
}

func NewHandler(app *Application) http.Handler {
	r := chi.NewMux()

	r.Post("/api/users", createUser(app))
	r.Get("/api/users/{id}", getUser(app))
	r.Get("/api/users", getAllUsers(app))
	r.Put("/api/users/{id}", updateUser(app))
	r.Delete("/api/users/{id}", deleteUser(app))

	return r
}

func createUser(app *Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body UserPostPut
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			SendJSON(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}

		if body.FirstName == "" {
			SendJSON(w, Response{Error: "invalid FirstName"}, http.StatusBadRequest)
			return
		}

		if body.LastName == "" {
			SendJSON(w, Response{Error: "invalid LastName"}, http.StatusBadRequest)
			return
		}

		if body.Biography == "" {
			SendJSON(w, Response{Error: "invalid Biography"}, http.StatusBadRequest)
			return
		}

		user := app.Insert(UserSchema(body))
		SendJSON(w, Response{Data: user}, http.StatusCreated)
	}
}

func updateUser(app *Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body UserPostPut
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			SendJSON(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}

		if body.FirstName == "" {
			SendJSON(w, Response{Error: "invalid FirstName"}, http.StatusBadRequest)
			return
		}

		if body.LastName == "" {
			SendJSON(w, Response{Error: "invalid LastName"}, http.StatusBadRequest)
			return
		}

		if body.Biography == "" {
			SendJSON(w, Response{Error: "invalid Biography"}, http.StatusBadRequest)
			return
		}

		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			SendJSON(w, Response{Error: "invalid id"}, http.StatusBadRequest)
			return
		}

		user := app.Update(id, UserSchema(body))
		if user == nil {
			SendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		SendJSON(w, Response{Data: user}, http.StatusOK)
	}
}

func getUser(app *Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			SendJSON(w, Response{Error: "invalid id"}, http.StatusBadRequest)
			return
		}

		user := app.FindById(id)
		if user == nil {
			SendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}
		SendJSON(w, Response{Data: user}, http.StatusOK)
	}
}

func getAllUsers(app *Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		SendJSON(w, Response{Data: app.FindAll()}, http.StatusOK)
	}
}

func deleteUser(app *Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			SendJSON(w, Response{Error: "invalid id"}, http.StatusBadRequest)
			return
		}

		user := app.Delete(id)
		if user == nil {
			SendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}
		SendJSON(w, Response{Data: user}, http.StatusOK)
	}
}
