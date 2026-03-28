package repositories

import (
	"context"
	"database/sql"

	"url_shorty.com/models"
)

type UrlRepository interface {
	getterRepository[models.Url]
	crudRepository[models.Url]
}

type urlRepository struct {
	DB *sql.DB
}

func NewUrlRepository(db *sql.DB) UrlRepository {
	return &urlRepository{DB: db}
}

func (r *urlRepository) Insert(url models.Url, ctx context.Context) (*int64, error) {
	res, err := r.DB.ExecContext(
		ctx,
		"INSERT INTO urls(url) VALUES(?);",
		url.Url,
	)

	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()

	if err != nil {
		return nil, err
	}

	return &id, err
}

func (r *urlRepository) Update(url models.Url, id int64, ctx context.Context) (*int64, error) {
	res, err := r.DB.ExecContext(
		ctx,
		"UPDATE urls SET url = ? WHERE id = ?;",
		url.Url,
		id,
	)

	if err != nil {
		return nil, err
	}

	aftdRows, err := res.RowsAffected()

	if err != nil {
		return nil, err
	}

	return &aftdRows, nil
}

func (r *urlRepository) Get(ctx context.Context) ([]models.Url, error) {
	rows, err := r.DB.QueryContext(ctx, "SELECT * FROM urls ORDER BY expires_in DESC;")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	urls := []models.Url{}

	for rows.Next() {
		var u models.Url

		err := rows.Scan(
			&u.Id,
			&u.Url,
			&u.ExpiresIn,
			&u.CreatedAt,
			&u.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		urls = append(urls, u)
	}

	return urls, nil
}

func (r *urlRepository) GetByID(id int64, ctx context.Context) (*models.Url, error) {
	var u models.Url

	err := r.DB.
		QueryRowContext(
			ctx,
			"SELECT * FROM urls WHERE id = ?;",
			id,
		).
		Scan(
			&u.Id,
			&u.Url,
			&u.ExpiresIn,
			&u.CreatedAt,
			&u.UpdatedAt,
		)

	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *urlRepository) Delete(id int64, ctx context.Context) error {
	_, err := r.DB.ExecContext(
		ctx,
		"DELETE FROM urls WHERE id = ?;",
		id,
	)

	return err
}
