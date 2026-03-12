package user

import "time"

type User struct {
	ID             uint64     `json:"id"`
	Names          string     `json:"names"`
	Sex            *string    `json:"sex"`
	Phone          string     `json:"phone"`
	Email          string     `json:"email"`
	Age            *uint8     `json:"age"`
	Identification *string    `json:"identification"`
	PhotoURL       *string    `json:"photo_url"`
	RoleID         uint8      `json:"role_id"`
	Role           string     `json:"role,omitempty"`
	PasswordHash   string     `json:"-"`
	Birthdate      *string    `json:"birthdate"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}

type ListFilter struct {
	Names string
	Role  string
	Fecha string
	Page  int
	Limit int
}

type ListResult struct {
	Data  []User `json:"data"`
	Total int    `json:"total"`
}
