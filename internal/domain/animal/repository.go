package animal

import "context"

type Repository interface {
	FindAll(ctx context.Context, filter ListFilter) (ListResult, error)
	FindByID(ctx context.Context, id uint64) (*Animal, error)
	Create(ctx context.Context, a *Animal) (uint64, error)
	Update(ctx context.Context, a *Animal) error
	SoftDelete(ctx context.Context, id uint64) error
	SaveVaccines(ctx context.Context, animalID uint64, vaccines []Vaccine) error
	DeleteVaccines(ctx context.Context, animalID uint64) error
}
