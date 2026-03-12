package mysql

import (
	"context"
	"database/sql"

	"github.com/scanimal/api/internal/domain/category"
)

type CategoryRepository struct{ db *sql.DB }

func NewCategoryRepository(db *sql.DB) *CategoryRepository { return &CategoryRepository{db: db} }

func (r *CategoryRepository) FindAll(ctx context.Context) ([]category.Category, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, is_active, created_at, updated_at FROM categories WHERE deleted_at IS NULL ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cats []category.Category
	for rows.Next() {
		var c category.Category
		rows.Scan(&c.ID, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
		cats = append(cats, c)
	}
	if cats == nil {
		cats = []category.Category{}
	}
	return cats, nil
}

func (r *CategoryRepository) FindByID(ctx context.Context, id uint64) (*category.Category, error) {
	var c category.Category
	err := r.db.QueryRowContext(ctx, `SELECT id, name, is_active, created_at, updated_at FROM categories WHERE id=? AND deleted_at IS NULL`, id).
		Scan(&c.ID, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	return &c, err
}

func (r *CategoryRepository) Create(ctx context.Context, name string) (uint64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO categories (name) VALUES (?)`, name)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *CategoryRepository) Update(ctx context.Context, id uint64, name string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE categories SET name=? WHERE id=? AND deleted_at IS NULL`, name, id)
	return err
}

func (r *CategoryRepository) SoftDelete(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE categories SET deleted_at=NOW(), is_active=0 WHERE id=?`, id)
	return err
}
