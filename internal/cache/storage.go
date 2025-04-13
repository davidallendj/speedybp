package cache

type storage[T any] interface {
	Create(*T) (*T, error)
	List() []*T
	Get(id string) (*T, error)
	Update() (*T, error)
	Delete(id string)
}

type Storage[T any] struct{}
