package service

import (
	"context"
	"fmt"

	"otel-demo/internal/database"
	"otel-demo/internal/observability"

	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

const serviceName = "otel-demo/user-service"

type UserService struct {
	db           *database.DB
	tracer       trace.Tracer
	requestCount metric.Int64Counter
	requestDur   metric.Float64Histogram
	businessOps  metric.Int64Counter
}

func NewUserService(db *database.DB) (*UserService, error) {
	tracer := otel.Tracer(serviceName)
	meter := otel.Meter(serviceName)

	requestCount, err := meter.Int64Counter("user_service_requests_total",
		metric.WithDescription("Total number of user service requests"))
	if err != nil {
		return nil, fmt.Errorf("failed to create request counter: %w", err)
	}

	requestDur, err := meter.Float64Histogram("user_service_request_duration_seconds",
		metric.WithDescription("Duration of user service requests in seconds"))
	if err != nil {
		return nil, fmt.Errorf("failed to create request duration histogram: %w", err)
	}

	businessOps, err := meter.Int64Counter("user_service_operations_total",
		metric.WithDescription("Total number of business operations"))
	if err != nil {
		return nil, fmt.Errorf("failed to create business operations counter: %w", err)
	}

	return &UserService{
		db:           db,
		tracer:       tracer,
		requestCount: requestCount,
		requestDur:   requestDur,
		businessOps:  businessOps,
	}, nil
}

func (s *UserService) CreateUser(ctx context.Context, req database.CreateUserRequest) (*database.User, error) {
	ctx, span := s.tracer.Start(ctx, "UserService.CreateUser")
	defer span.End()

	s.requestCount.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "create")))
	s.businessOps.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "user_creation")))

	observability.LogWithTrace(ctx, logrus.InfoLevel, "Creating new user").
		WithField("name", req.Name).
		WithField("email", req.Email).
		Info("Creating new user")

	user, err := s.db.CreateUser(ctx, req)
	if err != nil {
		span.RecordError(err)
		observability.LogWithTrace(ctx, logrus.ErrorLevel, "Failed to create user").
			WithError(err).
			Error("Failed to create user")
		return nil, err
	}

	span.SetAttributes(attribute.Int("user.id", user.ID))
	observability.LogWithTrace(ctx, logrus.InfoLevel, "User created successfully").
		WithField("user_id", user.ID).
		Info("User created successfully")

	return user, nil
}

func (s *UserService) GetUser(ctx context.Context, id int) (*database.User, error) {
	ctx, span := s.tracer.Start(ctx, "UserService.GetUser")
	defer span.End()

	s.requestCount.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "get")))

	span.SetAttributes(attribute.Int("user.id", id))

	observability.LogWithTrace(ctx, logrus.InfoLevel, "Getting user").
		WithField("user_id", id).
		Info("Getting user")

	user, err := s.db.GetUser(ctx, id)
	if err != nil {
		span.RecordError(err)
		observability.LogWithTrace(ctx, logrus.ErrorLevel, "Failed to get user").
			WithField("user_id", id).
			WithError(err).
			Error("Failed to get user")
		return nil, err
	}

	observability.LogWithTrace(ctx, logrus.InfoLevel, "User retrieved successfully").
		WithField("user_id", id).
		Info("User retrieved successfully")

	return user, nil
}

func (s *UserService) ListUsers(ctx context.Context) ([]database.User, error) {
	ctx, span := s.tracer.Start(ctx, "UserService.ListUsers")
	defer span.End()

	s.requestCount.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "list")))

	observability.LogWithTrace(ctx, logrus.InfoLevel, "Listing users").
		Info("Listing users")

	users, err := s.db.ListUsers(ctx)
	if err != nil {
		span.RecordError(err)
		observability.LogWithTrace(ctx, logrus.ErrorLevel, "Failed to list users").
			WithError(err).
			Error("Failed to list users")
		return nil, err
	}

	span.SetAttributes(attribute.Int("users.count", len(users)))
	observability.LogWithTrace(ctx, logrus.InfoLevel, "Users listed successfully").
		WithField("count", len(users)).
		Info("Users listed successfully")

	return users, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id int, req database.UpdateUserRequest) (*database.User, error) {
	ctx, span := s.tracer.Start(ctx, "UserService.UpdateUser")
	defer span.End()

	s.requestCount.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "update")))
	s.businessOps.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "user_update")))

	span.SetAttributes(attribute.Int("user.id", id))

	observability.LogWithTrace(ctx, logrus.InfoLevel, "Updating user").
		WithField("user_id", id).
		Info("Updating user")

	user, err := s.db.UpdateUser(ctx, id, req)
	if err != nil {
		span.RecordError(err)
		observability.LogWithTrace(ctx, logrus.ErrorLevel, "Failed to update user").
			WithField("user_id", id).
			WithError(err).
			Error("Failed to update user")
		return nil, err
	}

	observability.LogWithTrace(ctx, logrus.InfoLevel, "User updated successfully").
		WithField("user_id", id).
		Info("User updated successfully")

	return user, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	ctx, span := s.tracer.Start(ctx, "UserService.DeleteUser")
	defer span.End()

	s.requestCount.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "delete")))
	s.businessOps.Add(ctx, 1, metric.WithAttributes(attribute.String("operation", "user_deletion")))

	span.SetAttributes(attribute.Int("user.id", id))

	observability.LogWithTrace(ctx, logrus.InfoLevel, "Deleting user").
		WithField("user_id", id).
		Info("Deleting user")

	err := s.db.DeleteUser(ctx, id)
	if err != nil {
		span.RecordError(err)
		observability.LogWithTrace(ctx, logrus.ErrorLevel, "Failed to delete user").
			WithField("user_id", id).
			WithError(err).
			Error("Failed to delete user")
		return err
	}

	observability.LogWithTrace(ctx, logrus.InfoLevel, "User deleted successfully").
		WithField("user_id", id).
		Info("User deleted successfully")

	return nil
}
