package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/kkazantsevrv/department-api/internal/service"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /departments/", h.CreateDepartment)
	mux.HandleFunc("POST /departments/{id}/employees/", h.CreateEmployee)
	mux.HandleFunc("GET /departments/{id}", h.GetDepartment)
	mux.HandleFunc("PATCH /departments/{id}", h.UpdateDepartment)
	mux.HandleFunc("DELETE /departments/{id}", h.DeleteDepartment)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func (h *Handler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		ParentID *int   `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	dept, err := h.svc.CreateDepartment(r.Context(), req.Name, req.ParentID)
	if err != nil {
		if err == service.ErrValidation {
			writeError(w, http.StatusBadRequest, err)
		} else {
			writeError(w, http.StatusInternalServerError, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, dept)
}

func (h *Handler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	deptID, _ := strconv.Atoi(r.PathValue("id"))

	var req struct {
		FullName string     `json:"full_name"`
		Position string     `json:"position"`
		HiredAt  *time.Time `json:"hired_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	emp, err := h.svc.CreateEmployee(r.Context(), deptID, req.FullName, req.Position, req.HiredAt)
	if err != nil {
		if err == service.ErrNotFound {
			writeError(w, http.StatusNotFound, err)
		} else if err == service.ErrValidation {
			writeError(w, http.StatusBadRequest, err)
		} else {
			writeError(w, http.StatusInternalServerError, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, emp)
}

func (h *Handler) GetDepartment(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	depth, _ := strconv.Atoi(r.URL.Query().Get("depth"))
	if depth == 0 {
		depth = 1
	}

	includeEmp := r.URL.Query().Get("include_employees") != "false"

	dept, err := h.svc.GetDepartmentTree(r.Context(), id, depth, includeEmp)
	if err != nil {
		if err == service.ErrNotFound {
			writeError(w, http.StatusNotFound, err)
		} else {
			writeError(w, http.StatusInternalServerError, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, dept)
}

func (h *Handler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	var req struct {
		Name     *string `json:"name"`
		ParentID *int    `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	dept, err := h.svc.UpdateDepartment(r.Context(), id, req.Name, req.ParentID)
	if err != nil {
		if err == service.ErrConflict {
			writeError(w, http.StatusConflict, err) //
		} else if err == service.ErrNotFound {
			writeError(w, http.StatusNotFound, err)
		} else if err == service.ErrValidation {
			writeError(w, http.StatusBadRequest, err)
		} else {
			writeError(w, http.StatusInternalServerError, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, dept)
}

func (h *Handler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	mode := r.URL.Query().Get("mode")

	var reassignTo *int
	if rt := r.URL.Query().Get("reassign_to_department_id"); rt != "" {
		parsed, _ := strconv.Atoi(rt)
		reassignTo = &parsed
	}

	if err := h.svc.DeleteDepartment(r.Context(), id, mode, reassignTo); err != nil {
		if err == service.ErrNotFound {
			writeError(w, http.StatusNotFound, err)
		} else if err == service.ErrValidation {
			writeError(w, http.StatusBadRequest, err)
		} else {
			writeError(w, http.StatusInternalServerError, err)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
