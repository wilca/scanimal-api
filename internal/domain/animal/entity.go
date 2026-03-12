package animal

import "time"

type Animal struct {
	ID           uint64     `json:"id"`
	Name         string     `json:"name"`
	CategoryID   uint64     `json:"category_id"`
	Category     string     `json:"category,omitempty"`
	Breed        string     `json:"breed"`
	Age          *uint8     `json:"age"`
	Weight       *float64   `json:"weight"`
	Height       *float64   `json:"height"`
	Width        *float64   `json:"width"`
	Length       *float64   `json:"length"`
	Description  *string    `json:"description"`
	PhotoURL     *string    `json:"photo_url"`
	Phone        *string    `json:"phone"`
	Email        *string    `json:"email"`
	Address      *string    `json:"address"`
	AddressExtra *string    `json:"address_extra"`
	IsActive     bool       `json:"is_active"`
	Vaccines     []Vaccine  `json:"vaccines,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

type Vaccine struct {
	ID       uint64  `json:"id"`
	AnimalID uint64  `json:"animal_id,omitempty"`
	Name     string  `json:"name"`
	Date     *string `json:"date"`
}

type ListFilter struct {
	Nombre    string
	Categoria string
	Edad      string
	Fecha     string
	Page      int
	Limit     int
}

type ListResult struct {
	Data  []Animal `json:"data"`
	Total int      `json:"total"`
}
