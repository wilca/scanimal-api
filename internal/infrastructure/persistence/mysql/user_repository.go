package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/scanimal/api/internal/domain/user"
)

type UserRepository struct{ db *sql.DB }

func NewUserRepository(db *sql.DB) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	var u user.User
	err := r.db.QueryRowContext(ctx, `
		SELECT u.id, u.names, u.sex, u.phone, u.email, u.age, u.identification,
		       u.photo_url, u.role_id, IFNULL(ro.name,'') as role,
		       u.password_hash, u.birthdate, u.is_active, u.created_at, u.updated_at
		FROM users u
		LEFT JOIN roles ro ON ro.id=u.role_id
		WHERE u.email=? AND u.deleted_at IS NULL`, email).
		Scan(&u.ID, &u.Names, &u.Sex, &u.Phone, &u.Email, &u.Age, &u.Identification,
			&u.PhotoURL, &u.RoleID, &u.Role, &u.PasswordHash, &u.Birthdate,
			&u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	return &u, err
}

func (r *UserRepository) FindByID(ctx context.Context, id uint64) (*user.User, error) {
	var u user.User
	err := r.db.QueryRowContext(ctx, `
		SELECT u.id, u.names, u.sex, u.phone, u.email, u.age, u.identification,
		       u.photo_url, u.role_id, IFNULL(ro.name,'') as role,
		       u.password_hash, u.birthdate, u.is_active, u.created_at, u.updated_at
		FROM users u
		LEFT JOIN roles ro ON ro.id=u.role_id
		WHERE u.id=? AND u.deleted_at IS NULL`, id).
		Scan(&u.ID, &u.Names, &u.Sex, &u.Phone, &u.Email, &u.Age, &u.Identification,
			&u.PhotoURL, &u.RoleID, &u.Role, &u.PasswordHash, &u.Birthdate,
			&u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	return &u, err
}

func (r *UserRepository) FindAll(ctx context.Context, f user.ListFilter) (user.ListResult, error) {
	where := []string{"u.deleted_at IS NULL"}
	args := []interface{}{}

	if f.Names != "" {
		where = append(where, "u.names LIKE ?")
		args = append(args, "%"+f.Names+"%")
	}
	if f.Role != "" {
		where = append(where, "ro.name=?")
		args = append(args, f.Role)
	}

	whereClause := "WHERE " + strings.Join(where, " AND ")
	var total int
	r.db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM users u LEFT JOIN roles ro ON ro.id=u.role_id %s`, whereClause), args...).Scan(&total)

	offset := (f.Page - 1) * f.Limit
	query := fmt.Sprintf(`
		SELECT u.id, u.names, u.email, u.phone, u.role_id, IFNULL(ro.name,'') as role, u.is_active, u.created_at
		FROM users u LEFT JOIN roles ro ON ro.id=u.role_id
		%s ORDER BY u.created_at DESC LIMIT ? OFFSET ?`, whereClause)

	args = append(args, f.Limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return user.ListResult{}, err
	}
	defer rows.Close()

	var users []user.User
	for rows.Next() {
		var u user.User
		rows.Scan(&u.ID, &u.Names, &u.Email, &u.Phone, &u.RoleID, &u.Role, &u.IsActive, &u.CreatedAt)
		users = append(users, u)
	}
	if users == nil {
		users = []user.User{}
	}
	return user.ListResult{Data: users, Total: total}, nil
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) (uint64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO users (names, sex, phone, email, age, identification, photo_url, role_id, password_hash, birthdate)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		u.Names, u.Sex, u.Phone, u.Email, u.Age, u.Identification, u.PhotoURL, u.RoleID, u.PasswordHash, u.Birthdate)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *UserRepository) Update(ctx context.Context, u *user.User) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users SET names=?, sex=?, phone=?, identification=?, photo_url=?, birthdate=?
		WHERE id=? AND deleted_at IS NULL`,
		u.Names, u.Sex, u.Phone, u.Identification, u.PhotoURL, u.Birthdate, u.ID)
	return err
}

func (r *UserRepository) UpdateRole(ctx context.Context, id uint64, roleID uint8) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET role_id=? WHERE id=?`, roleID, id)
	return err
}

func (r *UserRepository) SoftDelete(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET deleted_at=NOW(), is_active=0 WHERE id=?`, id)
	return err
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id uint64, fields map[string]interface{}) error {
	// Only safe fields
	allowed := map[string]bool{"names": true, "phone": true, "identification": true, "photo_url": true, "birthdate": true}
	sets := []string{}
	args := []interface{}{}
	for k, v := range fields {
		if allowed[k] {
			sets = append(sets, k+"=?")
			args = append(args, v)
		}
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := r.db.ExecContext(ctx, fmt.Sprintf("UPDATE users SET %s WHERE id=?", strings.Join(sets, ",")), args...)
	return err
}
