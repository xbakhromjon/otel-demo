package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "otel-demo/database"

type DB struct {
	pool   *pgxpool.Pool
	tracer trace.Tracer
}

func New(databaseURL string) (*DB, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	tracer := otel.Tracer(tracerName)

	return &DB{
		pool:   pool,
		tracer: tracer,
	}, nil
}

func (db *DB) Close() {
	db.pool.Close()
}

func (db *DB) CreateUser(ctx context.Context, req CreateUserRequest) (*User, error) {
	ctx, span := db.tracer.Start(ctx, "db.CreateUser")
	defer span.End()

	span.SetAttributes(
		attribute.String("user.name", req.Name),
		attribute.String("user.email", req.Email),
	)

	var user User
	query := `
		INSERT INTO users (name, email)
		VALUES ($1, $2)
		RETURNING id, name, email, created_at, updated_at
	`

	err := db.pool.QueryRow(ctx, query, req.Name, req.Email).Scan(
		&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	span.SetAttributes(attribute.Int("user.id", user.ID))
	return &user, nil
}

func (db *DB) GetUser(ctx context.Context, id int) (*User, error) {
	ctx, span := db.tracer.Start(ctx, "db.GetUser")
	defer span.End()

	span.SetAttributes(attribute.Int("user.id", id))

	var user User
	query := `
		SELECT id, name, email, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	err := db.pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (db *DB) ListUsers(ctx context.Context) ([]User, error) {
	ctx, span := db.tracer.Start(ctx, "db.ListUsers")
	defer span.End()

	query := `
		SELECT id, name, email, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
	`

	rows, err := db.pool.Query(ctx, query)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			span.RecordError(err)
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	span.SetAttributes(attribute.Int("users.count", len(users)))
	return users, nil
}

func (db *DB) UpdateUser(ctx context.Context, id int, req UpdateUserRequest) (*User, error) {
	ctx, span := db.tracer.Start(ctx, "db.UpdateUser")
	defer span.End()

	span.SetAttributes(attribute.Int("user.id", id))

	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Name != nil {
		setParts = append(setParts, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *req.Name)
		argIndex++
		span.SetAttributes(attribute.String("user.name", *req.Name))
	}

	if req.Email != nil {
		setParts = append(setParts, fmt.Sprintf("email = $%d", argIndex))
		args = append(args, *req.Email)
		argIndex++
		span.SetAttributes(attribute.String("user.email", *req.Email))
	}

	if len(setParts) == 0 {
		return db.GetUser(ctx, id)
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE users
		SET %s
		WHERE id = $%d
		RETURNING id, name, email, created_at, updated_at
	`, fmt.Sprintf("%s", setParts), argIndex)

	var user User
	err := db.pool.QueryRow(ctx, query, args...).Scan(
		&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return &user, nil
}

func (db *DB) DeleteUser(ctx context.Context, id int) error {
	ctx, span := db.tracer.Start(ctx, "db.DeleteUser")
	defer span.End()

	span.SetAttributes(attribute.Int("user.id", id))

	query := `DELETE FROM users WHERE id = $1`
	result, err := db.pool.Exec(ctx, query, id)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}
