package service

import (
	"context"
	"fmt"
	"time"

	"otel-demo/internal/database"
	"otel-demo/internal/observability"

	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

const externalServiceName = "otel-demo/external-api-service"

type ExternalAPIService struct {
	client       *resty.Client
	baseURL      string
	tracer       trace.Tracer
	requestCount metric.Int64Counter
	requestDur   metric.Float64Histogram
	successRate  metric.Int64Counter
	errorCount   metric.Int64Counter
}

func NewExternalAPIService(baseURL string, timeout time.Duration) (*ExternalAPIService, error) {
	tracer := otel.Tracer(externalServiceName)
	meter := otel.Meter(externalServiceName)

	requestCount, err := meter.Int64Counter("external_api_requests_total",
		metric.WithDescription("Total number of external API requests"))
	if err != nil {
		return nil, fmt.Errorf("failed to create request counter: %w", err)
	}

	requestDur, err := meter.Float64Histogram("external_api_request_duration_seconds",
		metric.WithDescription("Duration of external API requests in seconds"))
	if err != nil {
		return nil, fmt.Errorf("failed to create request duration histogram: %w", err)
	}

	successRate, err := meter.Int64Counter("external_api_success_total",
		metric.WithDescription("Total number of successful external API requests"))
	if err != nil {
		return nil, fmt.Errorf("failed to create success counter: %w", err)
	}

	errorCount, err := meter.Int64Counter("external_api_errors_total",
		metric.WithDescription("Total number of external API errors"))
	if err != nil {
		return nil, fmt.Errorf("failed to create error counter: %w", err)
	}

	client := resty.New().
		SetTimeout(timeout).
		SetRetryCount(3).
		SetRetryWaitTime(1 * time.Second).
		SetRetryMaxWaitTime(5 * time.Second).
		SetTransport(otelhttp.NewTransport(nil))

	return &ExternalAPIService{
		client:       client,
		baseURL:      baseURL,
		tracer:       tracer,
		requestCount: requestCount,
		requestDur:   requestDur,
		successRate:  successRate,
		errorCount:   errorCount,
	}, nil
}

func (s *ExternalAPIService) GetUserPosts(ctx context.Context, userID int) ([]database.Post, error) {
	ctx, span := s.tracer.Start(ctx, "ExternalAPIService.GetUserPosts")
	defer span.End()

	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		s.requestDur.Record(ctx, duration, metric.WithAttributes(
			attribute.String("operation", "get_user_posts"),
			attribute.Int("user_id", userID),
		))
	}()

	s.requestCount.Add(ctx, 1, metric.WithAttributes(
		attribute.String("operation", "get_user_posts"),
		attribute.Int("user_id", userID),
	))

	span.SetAttributes(
		attribute.String("external.api.endpoint", fmt.Sprintf("/users/%d/posts", userID)),
		attribute.Int("user.id", userID),
	)

	observability.LogWithTrace(ctx, logrus.InfoLevel, "Fetching user posts from external API").
		WithField("user_id", userID).
		Info("Fetching user posts from external API")

	url := fmt.Sprintf("%s/users/%d/posts", s.baseURL, userID)
	var posts []database.Post

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&posts).
		SetHeader("Accept", "application/json").
		Get(url)

	if err != nil {
		s.errorCount.Add(ctx, 1, metric.WithAttributes(
			attribute.String("operation", "get_user_posts"),
			attribute.String("error_type", "network_error"),
		))
		span.RecordError(err)
		observability.LogWithTrace(ctx, logrus.ErrorLevel, "Failed to fetch user posts").
			WithField("user_id", userID).
			WithError(err).
			Error("Failed to fetch user posts")
		return nil, fmt.Errorf("failed to fetch user posts: %w", err)
	}

	if resp.StatusCode() != 200 {
		s.errorCount.Add(ctx, 1, metric.WithAttributes(
			attribute.String("operation", "get_user_posts"),
			attribute.String("error_type", "http_error"),
			attribute.Int("status_code", resp.StatusCode()),
		))
		err := fmt.Errorf("external API returned status %d", resp.StatusCode())
		span.RecordError(err)
		observability.LogWithTrace(ctx, logrus.ErrorLevel, "External API returned non-200 status").
			WithField("user_id", userID).
			WithField("status_code", resp.StatusCode()).
			Error("External API returned non-200 status")
		return nil, err
	}

	s.successRate.Add(ctx, 1, metric.WithAttributes(
		attribute.String("operation", "get_user_posts"),
	))

	span.SetAttributes(
		attribute.Int("posts.count", len(posts)),
		attribute.Int("response.status_code", resp.StatusCode()),
		attribute.String("response.time", resp.Time().String()),
	)

	observability.LogWithTrace(ctx, logrus.InfoLevel, "Successfully fetched user posts").
		WithField("user_id", userID).
		WithField("posts_count", len(posts)).
		WithField("response_time_ms", resp.Time().Milliseconds()).
		Info("Successfully fetched user posts")

	return posts, nil
}

func (s *ExternalAPIService) HealthCheck(ctx context.Context) error {
	ctx, span := s.tracer.Start(ctx, "ExternalAPIService.HealthCheck")
	defer span.End()

	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		s.requestDur.Record(ctx, duration, metric.WithAttributes(
			attribute.String("operation", "health_check"),
		))
	}()

	s.requestCount.Add(ctx, 1, metric.WithAttributes(
		attribute.String("operation", "health_check"),
	))

	observability.LogWithTrace(ctx, logrus.InfoLevel, "Checking external API health").
		Info("Checking external API health")

	url := fmt.Sprintf("%s/posts/1", s.baseURL)
	resp, err := s.client.R().
		SetContext(ctx).
		SetHeader("Accept", "application/json").
		Get(url)

	if err != nil {
		s.errorCount.Add(ctx, 1, metric.WithAttributes(
			attribute.String("operation", "health_check"),
			attribute.String("error_type", "network_error"),
		))
		span.RecordError(err)
		observability.LogWithTrace(ctx, logrus.ErrorLevel, "External API health check failed").
			WithError(err).
			Error("External API health check failed")
		return fmt.Errorf("external API health check failed: %w", err)
	}

	if resp.StatusCode() != 200 {
		s.errorCount.Add(ctx, 1, metric.WithAttributes(
			attribute.String("operation", "health_check"),
			attribute.String("error_type", "http_error"),
			attribute.Int("status_code", resp.StatusCode()),
		))
		err := fmt.Errorf("external API health check returned status %d", resp.StatusCode())
		span.RecordError(err)
		observability.LogWithTrace(ctx, logrus.ErrorLevel, "External API health check returned non-200 status").
			WithField("status_code", resp.StatusCode()).
			Error("External API health check returned non-200 status")
		return err
	}

	s.successRate.Add(ctx, 1, metric.WithAttributes(
		attribute.String("operation", "health_check"),
	))

	span.SetAttributes(
		attribute.Int("response.status_code", resp.StatusCode()),
		attribute.String("response.time", resp.Time().String()),
	)

	observability.LogWithTrace(ctx, logrus.InfoLevel, "External API health check passed").
		WithField("response_time_ms", resp.Time().Milliseconds()).
		Info("External API health check passed")

	return nil
}
