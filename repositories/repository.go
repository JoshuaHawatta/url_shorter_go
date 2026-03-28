package repositories

import "context"

type inserterRepository[T any] interface {
	Insert(T, context.Context) (*int64, error)
}

type updaterRepository[T any] interface {
	Update(T, int64, context.Context) (*int64, error)
}

type getterRepository[T any] interface {
	GetByID(int64, context.Context) (*T, error)
}

type deleterRepository interface {
	Delete(int64, context.Context) error
}

type listerRepository[T any] interface {
	Get(context.Context) ([]T, error)
}

type crudRepository[T any] interface {
	inserterRepository[T]
	listerRepository[T]
	updaterRepository[T]
	deleterRepository
}
