package service

import (
	"context"
)

// Repository TODO test this
type Repository[TYPE any, ID any] interface {
	SaveOrUpdate(context.Context, *TYPE) (bool, error)

	Save(context.Context, *TYPE) (bool, error)

	SaveAll(context.Context, []TYPE) error

	FindByID(context.Context, ID) (*TYPE, error)

	FindAll(context.Context) ([]TYPE, error)

	Update(context.Context, *TYPE) (bool, error)

	DeleteByID(context.Context, ID) (bool, error)

	UpdateAtomic(ctx context.Context, incoming TYPE, updateRulesFn func(existing *TYPE) (*TYPE, error)) (*TYPE, error)

	UpdateBatchAtomic(ctx context.Context, incoming []TYPE, updateRulesFn func(existing *TYPE) (*TYPE, error)) ([]*TYPE, error)
}
