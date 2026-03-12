package control

import "time"

type Control struct {
	ID          uint64     `json:"id"`
	AnimalID    uint64     `json:"animal_id"`
	AnimalName  string     `json:"animal_name,omitempty"`
	Reason      string     `json:"reason"`
	Medication  string     `json:"medication"`
	Description string     `json:"description"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

type ListFilter struct {
	AnimalID string
	Motivo   string
	Fecha    string
	Page     int
	Limit    int
}

type ListResult struct {
	Data  []Control `json:"data"`
	Total int       `json:"total"`
}
