package repository

import (
	"context"
	"database/sql"
	"time"
	
	db "well-found-api/db/sqlc"
)

type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (sql.Result, error)
	GetByID(ctx context.Context, id int32) (db.User, error)
	Update(ctx context.Context, id int32, name string, dob time.Time) error
	Delete(ctx context.Context, id int32) error
	List(ctx context.Context, limit, offset int32) ([]db.User, error)
	Count(ctx context.Context) (int64, error)
}

type userRepository struct {
	database *sql.DB
	queries  *db.Queries
}

func NewUserRepository(database *sql.DB) UserRepository {
	return &userRepository{
		database: database,
		queries:  db.New(database),
	}
}

func (r *userRepository) Create(ctx context.Context, name string, dob time.Time) (sql.Result, error) {
	return r.queries.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
}

func (r *userRepository) GetByID(ctx context.Context, id int32) (db.User, error) {
	return r.queries.GetUserByID(ctx, id)
}

func (r *userRepository) Update(ctx context.Context, id int32, name string, dob time.Time) error {
	return r.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  dob,
	})
}

func (r *userRepository) Delete(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}

func (r *userRepository) List(ctx context.Context, limit, offset int32) ([]db.User, error) {
	return r.queries.ListUsers(ctx, db.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (r *userRepository) Count(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}
