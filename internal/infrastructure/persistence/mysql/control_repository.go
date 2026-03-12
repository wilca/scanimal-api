package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/scanimal/api/internal/domain/control"
)

type ControlRepository struct{ db *sql.DB }

func NewControlRepository(db *sql.DB) *ControlRepository { return &ControlRepository{db: db} }

func (r *ControlRepository) FindAll(ctx context.Context, f control.ListFilter) (control.ListResult, error) {
	where := []string{"c.deleted_at IS NULL"}
	args := []interface{}{}

	if f.AnimalID != "" {
		where = append(where, "c.animal_id=?")
		args = append(args, f.AnimalID)
	}

	whereClause := "WHERE " + strings.Join(where, " AND ")

	var total int
	r.db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM controls c %s`, whereClause), args...).Scan(&total)

	offset := (f.Page - 1) * f.Limit
	query := fmt.Sprintf(`
		SELECT c.id, c.animal_id, IFNULL(a.name,'') as animal_name,
		       c.reason, c.medication, c.description, c.is_active, c.created_at, c.updated_at
		FROM controls c
		LEFT JOIN animals a ON a.id=c.animal_id
		%s ORDER BY c.created_at DESC LIMIT ? OFFSET ?`, whereClause)

	args = append(args, f.Limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return control.ListResult{}, err
	}
	defer rows.Close()

	var controls []control.Control
	for rows.Next() {
		var ctrl control.Control
		rows.Scan(&ctrl.ID, &ctrl.AnimalID, &ctrl.AnimalName,
			&ctrl.Reason, &ctrl.Medication, &ctrl.Description,
			&ctrl.IsActive, &ctrl.CreatedAt, &ctrl.UpdatedAt)
		controls = append(controls, ctrl)
	}
	if controls == nil {
		controls = []control.Control{}
	}
	return control.ListResult{Data: controls, Total: total}, nil
}

func (r *ControlRepository) FindByID(ctx context.Context, id uint64) (*control.Control, error) {
	var ctrl control.Control
	err := r.db.QueryRowContext(ctx, `
		SELECT c.id, c.animal_id, IFNULL(a.name,''), c.reason, c.medication, c.description, c.is_active, c.created_at
		FROM controls c LEFT JOIN animals a ON a.id=c.animal_id
		WHERE c.id=? AND c.deleted_at IS NULL`, id).
		Scan(&ctrl.ID, &ctrl.AnimalID, &ctrl.AnimalName, &ctrl.Reason, &ctrl.Medication, &ctrl.Description, &ctrl.IsActive, &ctrl.CreatedAt)
	return &ctrl, err
}

func (r *ControlRepository) Create(ctx context.Context, ctrl *control.Control) (uint64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO controls (animal_id, reason, medication, description) VALUES (?,?,?,?)`,
		ctrl.AnimalID, ctrl.Reason, ctrl.Medication, ctrl.Description)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *ControlRepository) SoftDelete(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE controls SET deleted_at=NOW(), is_active=0 WHERE id=?`, id)
	return err
}
