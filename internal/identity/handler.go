package identity

import (
	"encoding/json/v2"
	"log"
	"net/http"

	"treevia.com/api/internal/httpx"
)

type handler struct {
	registerService *registerService
}

func NewHandler(registerService *registerService) *handler {
	return &handler{registerService: registerService}
}

func (h *handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/companies/register", h.RegisterCompany)
}

func (h *handler) RegisterCompany(w http.ResponseWriter, r *http.Request) {
	var req RegisterCompanyRequest

	// 1. Syntactic check: Read and parse JSON directly from the request stream
	if err := json.UnmarshalRead(r.Body, &req); err != nil {
		httpx.WriteProblem(
			w,
			http.StatusBadRequest,
			"Invalid JSON",
			"The request body could not be parsed as valid JSON.",
		)
		return
	}

	// 2. Semantic check: Evaluate custom business rules
	if problems := req.Valid(); problems.HasErrors() {
		httpx.WriteValidationProblem(w, problems)
		return
	}

	// 3. Save data
	if err := h.registerService.registerCompany(r.Context(), &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	// 4. Success state
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.MarshalWrite(w, req); err != nil {
		log.Println(err.Error())
		return
	}
}
