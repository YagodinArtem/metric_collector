package service

type Repository[TYPE any, ID any] interface {
	SaveOrUpdate(*TYPE) (bool, error)

	Save(*TYPE) (bool, error)

	SaveAll([]TYPE) error

	FindByID(ID) (*TYPE, error)

	FindAll() ([]TYPE, error)

	Update(*TYPE) (bool, error)

	DeleteByID(ID) (bool, error)

	WithTx(fn func(tx Repository[TYPE, ID]) error) error
}
