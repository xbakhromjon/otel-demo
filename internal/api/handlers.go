package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"otel-demo/internal/database"
	"otel-demo/internal/observability"
	"otel-demo/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type Handlers struct {
	userService        *service.UserService
	externalAPIService *service.ExternalAPIService
	tracer             trace.Tracer
	errorCount         metric.Int64Counter
}

func NewHandlers(userService *service.UserService, externalAPIService *service.ExternalAPIService) (*Handlers, error) {
	tracer := otel.Tracer("otel-demo/handlers")
	meter := otel.Meter("otel-demo/handlers")

	errorCount, err := meter.Int64Counter("handler_errors_total",
		metric.WithDescription("Total number of handler errors"))
	if err != nil {
		return nil, fmt.Errorf("failed to create error counter: %w", err)
	}

	return &Handlers{
		userService:        userService,
		externalAPIService: externalAPIService,
		tracer:             tracer,
		errorCount:         errorCount,
	}, nil
}

func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Handlers.CreateUser")
	defer span.End()

	var req database.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.handleError(ctx, w, "Invalid JSON", http.StatusBadRequest, err)
		return
	}

	span.SetAttributes(
		attribute.String("user.name", req.Name),
		attribute.String("user.email", req.Email),
	)

	user, err := h.userService.CreateUser(ctx, req)
	if err != nil {
		h.handleError(ctx, w, "Failed to create user", http.StatusInternalServerError, err)
		return
	}

	h.writeJSON(w, http.StatusCreated, user)
}

func (h *Handlers) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Handlers.GetUser")
	defer span.End()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.handleError(ctx, w, "Invalid user ID", http.StatusBadRequest, err)
		return
	}

	span.SetAttributes(attribute.Int("user.id", id))

	user, err := h.userService.GetUser(ctx, id)
	if err != nil {
		h.handleError(ctx, w, "User not found", http.StatusNotFound, err)
		return
	}

	h.writeJSON(w, http.StatusOK, user)
}

func (h *Handlers) ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Handlers.ListUsers")
	defer span.End()

	users, err := h.userService.ListUsers(ctx)
	if err != nil {
		h.handleError(ctx, w, "Failed to list users", http.StatusInternalServerError, err)
		return
	}

	span.SetAttributes(attribute.Int("users.count", len(users)))
	h.writeJSON(w, http.StatusOK, users)
}

func (h *Handlers) UpdateUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Handlers.UpdateUser")
	defer span.End()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.handleError(ctx, w, "Invalid user ID", http.StatusBadRequest, err)
		return
	}

	span.SetAttributes(attribute.Int("user.id", id))

	var req database.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.handleError(ctx, w, "Invalid JSON", http.StatusBadRequest, err)
		return
	}

	user, err := h.userService.UpdateUser(ctx, id, req)
	if err != nil {
		h.handleError(ctx, w, "Failed to update user", http.StatusInternalServerError, err)
		return
	}

	h.writeJSON(w, http.StatusOK, user)
}

func (h *Handlers) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Handlers.DeleteUser")
	defer span.End()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.handleError(ctx, w, "Invalid user ID", http.StatusBadRequest, err)
		return
	}

	span.SetAttributes(attribute.Int("user.id", id))

	err = h.userService.DeleteUser(ctx, id)
	if err != nil {
		h.handleError(ctx, w, "Failed to delete user", http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) GetUserPosts(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Handlers.GetUserPosts")
	defer span.End()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.handleError(ctx, w, "Invalid user ID", http.StatusBadRequest, err)
		return
	}

	span.SetAttributes(attribute.Int("user.id", id))

	_, err = h.userService.GetUser(ctx, id)
	if err != nil {
		h.handleError(ctx, w, "User not found", http.StatusNotFound, err)
		return
	}

	posts, err := h.externalAPIService.GetUserPosts(ctx, id)
	if err != nil {
		h.handleError(ctx, w, "Failed to fetch user posts", http.StatusServiceUnavailable, err)
		return
	}

	span.SetAttributes(attribute.Int("posts.count", len(posts)))
	h.writeJSON(w, http.StatusOK, posts)
}

func (h *Handlers) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Handlers.HealthCheck")
	defer span.End()

	health := map[string]interface{}{
		"status":    "ok",
		"timestamp": r.Header.Get("X-Request-Time"),
		"service":   "otel-demo",
	}

	err := h.externalAPIService.HealthCheck(ctx)
	if err != nil {
		health["external_api"] = "unhealthy"
		span.SetAttributes(attribute.String("external_api.status", "unhealthy"))

		observability.LogWithTrace(ctx, logrus.WarnLevel, "External API health check failed").
			WithError(err).
			Warn("External API health check failed")
	} else {
		health["external_api"] = "healthy"
		span.SetAttributes(attribute.String("external_api.status", "healthy"))
	}

	h.writeJSON(w, http.StatusOK, health)
}

func (h *Handlers) handleError(ctx context.Context, w http.ResponseWriter, message string, statusCode int, err error) {
	span := trace.SpanFromContext(ctx)
	span.RecordError(err)
	span.SetAttributes(
		attribute.String("error.message", message),
		attribute.Int("error.status_code", statusCode),
	)

	h.errorCount.Add(ctx, 1, metric.WithAttributes(
		attribute.String("error.type", message),
		attribute.Int("status_code", statusCode),
	))

	observability.LogWithTrace(ctx, logrus.ErrorLevel, message).
		WithError(err).
		WithField("status_code", statusCode).
		Error(message)

	errorResponse := map[string]interface{}{
		"error":     message,
		"status":    statusCode,
		"timestamp": "2024-01-01T00:00:00Z",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errorResponse)
}

func (h *Handlers) writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
