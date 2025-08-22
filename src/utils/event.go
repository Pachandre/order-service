package utils

type EventListener[T any] = func(value T)
type UnsubscribeFunc = func()
type Event[T any] struct {
	listener EventListener[T]
}

func (e *Event[T]) Subscribe(listener EventListener[T]) UnsubscribeFunc {
	e.listener = listener
	return func() {
		e.listener = nil
	}
}

func (e *Event[T]) Invoke(value T) {
	if e.listener != nil {
		e.listener(value)
	}
}
