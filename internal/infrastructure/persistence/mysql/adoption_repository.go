package mysql

import (
	"context"
	"database/sql"

	"github.com/scanimal/api/internal/domain/adoption"
)

type AdoptionRepository struct{ db *sql.DB }

func NewAdoptionRepository(db *sql.DB) *AdoptionRepository { return &AdoptionRepository{db: db} }

func (r *AdoptionRepository) FindAll(ctx context.Context, f adoption.ListFilter) (adoption.ListResult, error) {
	var total int
	r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM adoption_requests WHERE deleted_at IS NULL`).Scan(&total)

	offset := (f.Page - 1) * f.Limit
	rows, err := r.db.QueryContext(ctx, `
		SELECT ar.id, ar.request_number, ar.requester_name, ar.animal_id,
		       IFNULL(a.name,'') as animal_name, ar.phone, ar.email,
		       ar.description, ar.address, ar.status, ar.is_active, ar.created_at, ar.updated_at
		FROM adoption_requests ar
		LEFT JOIN animals a ON a.id=ar.animal_id
		WHERE ar.deleted_at IS NULL
		ORDER BY ar.created_at DESC LIMIT ? OFFSET ?`, f.Limit, offset)
	if err != nil {
		return adoption.ListResult{}, err
	}
	defer rows.Close()

	var list []adoption.AdoptionRequest
	for rows.Next() {
		var a adoption.AdoptionRequest
		rows.Scan(&a.ID, &a.RequestNumber, &a.RequesterName, &a.AnimalID,
			&a.AnimalName, &a.Phone, &a.Email, &a.Description, &a.Address,
			&a.Status, &a.IsActive, &a.CreatedAt, &a.UpdatedAt)
		list = append(list, a)
	}
	if list == nil {
		list = []adoption.AdoptionRequest{}
	}
	return adoption.ListResult{Data: list, Total: total}, nil
}

func (r *AdoptionRepository) FindByID(ctx context.Context, id uint64) (*adoption.AdoptionRequest, error) {
	var a adoption.AdoptionRequest
	err := r.db.QueryRowContext(ctx, `
		SELECT ar.id, ar.request_number, ar.requester_name, ar.animal_id,
		       IFNULL(an.name,''), ar.phone, ar.email, ar.description, ar.address, ar.status
		FROM adoption_requests ar LEFT JOIN animals an ON an.id=ar.animal_id
		WHERE ar.id=? AND ar.deleted_at IS NULL`, id).
		Scan(&a.ID, &a.RequestNumber, &a.RequesterName, &a.AnimalID,
			&a.AnimalName, &a.Phone, &a.Email, &a.Description, &a.Address, &a.Status)
	return &a, err
}

func (r *AdoptionRepository) Create(ctx context.Context, a *adoption.AdoptionRequest) (uint64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO adoption_requests (request_number, requester_name, animal_id, phone, email, description, address, status)
		VALUES (?,?,?,?,?,?,?,?)`,
		a.RequestNumber, a.RequesterName, a.AnimalID, a.Phone, a.Email, a.Description, a.Address, a.Status)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}
