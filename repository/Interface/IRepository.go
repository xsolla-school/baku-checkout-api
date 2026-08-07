package Interface

type Repository[T any] interface {
	Create(T) (bool, error)
	Update(any *T) (*T, error)
	Delete(id int) (bool, error)

	ReadAll() ([]T, error)
	Read(id int) (*T, error)
}
