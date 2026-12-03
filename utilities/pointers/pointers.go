package pointers

// Ptr returns a pointer to a new copy of v.
func Ptr[T any](v T) *T { return &v }

// ValueOrZero dereferences p or returns the zero value when p is nil.
func ValueOrZero[T any](p *T) T {
	if p != nil {
		return *p
	}
	var zero T
	return zero
}

// FirstNonNil returns the first non-nil pointer without copying the pointed-to value.
func FirstNonNil[T any](ptrs ...*T) *T {
	for _, p := range ptrs {
		if p != nil {
			return p
		}
	}
	return nil
}
