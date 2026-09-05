package httpx

import (
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
)

type Problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`

	InvalidParams []ValidationError `json:"invalid-params,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.MarshalWrite(w, data); err != nil {
		log.Printf("write json response: %v", err)
	}
}

func WriteProblem(
	w http.ResponseWriter,
	status int,
	title string,
	detail string,
) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)

	_ = json.MarshalWrite(w, Problem{
		Type:   "https://treevia.dev/problems",
		Title:  title,
		Status: status,
		Detail: detail,
	})
}

func WriteValidationProblem(
	w http.ResponseWriter,
	problems ValidationProblems,
) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusUnprocessableEntity)

	_ = json.MarshalWrite(w, Problem{
		Type:          "https://treevia.dev/problems/validation-error",
		Title:         "Validation failed",
		Status:        http.StatusUnprocessableEntity,
		Detail:        "One or more request parameters are invalid.",
		InvalidParams: problems,
	})
}

func WriteError(w http.ResponseWriter, err error) {
	var appErr *ValidationError

	if errors.As(err, &appErr) {
		WriteProblem(
			w,
			appErr.Status,
			http.StatusText(appErr.Status),
			appErr.Message,
		)
		return
	}

	log.Printf("unexpected error: %v", err)

	WriteProblem(
		w,
		http.StatusInternalServerError,
		"Internal Server Error",
		"An unexpected error occurred.",
	)
}
