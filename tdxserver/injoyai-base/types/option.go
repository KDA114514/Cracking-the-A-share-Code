package types

type Option[T any] func(*T)

type Defaulter[T any] interface {
	*T
	Default()
}

func NewOption[T any, P Defaulter[T]](ops ...Option[T]) *T {
	t := new(T)
	P.Default(t)
	for _, op := range ops {
		op(t)
	}
	return t
}
