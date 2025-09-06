package controllers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"queue-api/internal/controllers/dto"
	"queue-api/internal/mapper"
	"queue-api/internal/usecase"
)

type Controller struct {
	usecase usecase.UseCase
	logger  *slog.Logger
}

func NewController(usecase usecase.UseCase, logger *slog.Logger) *Controller {
	return &Controller{
		usecase: usecase,
		logger: logger,
	}
}

func (contr *Controller) PostEnqueue(w http.ResponseWriter, r *http.Request) {
	contr.logger.Info("PostEnqueue called")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var postEnqueueReq dto.PostEnqueueRequest
	if err := json.NewDecoder(r.Body).Decode(&postEnqueueReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()


	if err := contr.usecase.SubmitTask(r.Context(), mapper.FromRequestToDomainTask(postEnqueueReq)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "success",
	})
}

func (contr *Controller) GetHealthCheck(w http.ResponseWriter, r *http.Request) {
	contr.logger.Info("GetHealtchCheck called")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var getHealthCheckReq dto.GetHealthCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&getHealthCheckReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	status, err := contr.usecase.GetHealthCheck(r.Context(), getHealthCheckReq.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": status,
	})
}
