package repo

import "github.com/jackc/pgx/v5/pgxpool"

type UserRepo struct {
	DB *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return  &UserRepo{
		DB: db,
	}
}

