package adoption

import "time"

type AdoptionRequest struct {
	ID            uint64     `json:"id"`
	RequestNumber string     `json:"request_number"`
	RequesterName string     `json:"requester_name"`
	AnimalID      uint64     `json:"animal_id"`
	AnimalName    string     `json:"animal_name,omitempty"`
	Phone         string     `json:"phone"`
	Email         string     `json:"email"`
	Description   *string    `json:"description"`
	Address       string     `json:"address"`
	Status        string     `json:"status"`
	IsActive      bool       `json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
}

type ListFilter struct {
	Solicitante string
	Animal      string
	Numero      string
	Fecha       string
	Page        int
	Limit       int
}

type ListResult struct {
	Data  []AdoptionRequest `json:"data"`
	Total int               `json:"total"`
}
