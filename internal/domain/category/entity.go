package category

import "time"

type Category struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Repository interface {
	FindAll(ctx interface{}) ([]Category, error)
	FindByID(ctx interface{}, id uint64) (*Category, error)
	Create(ctx interface{}, name string) (uint64, error)
	Update(ctx interface{}, id uint64, name string) error
	SoftDelete(ctx interface{}, id uint64) error
}
