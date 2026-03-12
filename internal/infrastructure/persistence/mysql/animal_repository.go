package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/scanimal/api/internal/domain/animal"
)

type AnimalRepository struct{ db *sql.DB }

func NewAnimalRepository(db *sql.DB) *AnimalRepository { return &AnimalRepository{db: db} }

func (r *AnimalRepository) FindAll(ctx context.Context, f animal.ListFilter) (animal.ListResult, error) {
	where := []string{"a.deleted_at IS NULL"}
	args := []interface{}{}

	if f.Nombre != "" {
		where = append(where, "a.name LIKE ?")
		args = append(args, "%"+f.Nombre+"%")
	}
	if f.Categoria != "" {
		where = append(where, "c.name LIKE ?")
		args = append(args, "%"+f.Categoria+"%")
	}
	if f.Edad != "" {
		where = append(where, "a.age = ?")
		args = append(args, f.Edad)
	}

	whereClause := "WHERE " + strings.Join(where, " AND ")

	// Count
	var total int
	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM animals a LEFT JOIN categories c ON c.id=a.category_id %s`, whereClause)
	r.db.QueryRowContext(ctx, countSQL, args...).Scan(&total)

	// Paginate
	offset := (f.Page - 1) * f.Limit
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT a.id, a.name, IFNULL(c.name,'') as category, a.breed,
		       a.age, a.weight, a.photo_url, a.is_active, a.created_at
		FROM animals a
		LEFT JOIN categories c ON c.id = a.category_id
		%s
		ORDER BY a.created_at DESC
		LIMIT ? OFFSET ?`, whereClause)

	args = append(args, f.Limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return animal.ListResult{}, err
	}
	defer rows.Close()

	var animals []animal.Animal
	for rows.Next() {
		var a animal.Animal
		rows.Scan(&a.ID, &a.Name, &a.Category, &a.Breed, &a.Age, &a.Weight, &a.PhotoURL, &a.IsActive, &a.CreatedAt)
		animals = append(animals, a)
	}
	if animals == nil {
		animals = []animal.Animal{}
	}
	return animal.ListResult{Data: animals, Total: total}, nil
}

func (r *AnimalRepository) FindByID(ctx context.Context, id uint64) (*animal.Animal, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT a.id, a.name, a.category_id, IFNULL(c.name,'') as category,
		       a.breed, a.age, a.weight, a.height, a.width, a.length,
		       a.description, a.photo_url, a.phone, a.email,
		       a.address, a.address_extra, a.is_active, a.created_at, a.updated_at
		FROM animals a
		LEFT JOIN categories c ON c.id = a.category_id
		WHERE a.id=? AND a.deleted_at IS NULL`, id)

	var a animal.Animal
	err := row.Scan(&a.ID, &a.Name, &a.CategoryID, &a.Category,
		&a.Breed, &a.Age, &a.Weight, &a.Height, &a.Width, &a.Length,
		&a.Description, &a.PhotoURL, &a.Phone, &a.Email,
		&a.Address, &a.AddressExtra, &a.IsActive, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}

	// Load vaccines
	vrows, _ := r.db.QueryContext(ctx, `SELECT id, name, date FROM animal_vaccines WHERE animal_id=?`, id)
	if vrows != nil {
		defer vrows.Close()
		for vrows.Next() {
			var v animal.Vaccine
			vrows.Scan(&v.ID, &v.Name, &v.Date)
			a.Vaccines = append(a.Vaccines, v)
		}
	}

	return &a, nil
}

func (r *AnimalRepository) Create(ctx context.Context, a *animal.Animal) (uint64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO animals (name, category_id, breed, age, weight, height, width, length,
		    description, photo_url, phone, email, address, address_extra)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.Name, a.CategoryID, a.Breed, a.Age, a.Weight, a.Height, a.Width, a.Length,
		a.Description, a.PhotoURL, a.Phone, a.Email, a.Address, a.AddressExtra)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *AnimalRepository) Update(ctx context.Context, a *animal.Animal) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE animals SET name=?, category_id=?, breed=?, age=?, weight=?, height=?, width=?, length=?,
		    description=?, photo_url=?, phone=?, email=?, address=?, address_extra=?
		WHERE id=? AND deleted_at IS NULL`,
		a.Name, a.CategoryID, a.Breed, a.Age, a.Weight, a.Height, a.Width, a.Length,
		a.Description, a.PhotoURL, a.Phone, a.Email, a.Address, a.AddressExtra, a.ID)
	return err
}

func (r *AnimalRepository) SoftDelete(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE animals SET deleted_at=NOW(), is_active=0 WHERE id=?`, id)
	return err
}

func (r *AnimalRepository) SaveVaccines(ctx context.Context, animalID uint64, vaccines []animal.Vaccine) error {
	for _, v := range vaccines {
		r.db.ExecContext(ctx, `INSERT INTO animal_vaccines (animal_id, name, date) VALUES (?,?,?)`, animalID, v.Name, v.Date)
	}
	return nil
}

func (r *AnimalRepository) DeleteVaccines(ctx context.Context, animalID uint64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM animal_vaccines WHERE animal_id=?`, animalID)
	return err
}
