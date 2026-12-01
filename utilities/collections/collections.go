package collections

// Keys returns map keys in unspecified order in a new slice; it does not retain the map.
func Keys[K comparable, V any](m map[K]V) []K {
	out := make([]K, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// Values returns map values in unspecified order in a new slice; pointed-to values are not deep-copied.
func Values[K comparable, V any](m map[K]V) []V {
	out := make([]V, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

// Merge returns a new map with later maps overriding earlier entries. Nil maps are ignored and the result is non-nil.
func Merge[K comparable, V any](maps ...map[K]V) map[K]V {
	out := make(map[K]V)
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// Filter returns a new slice containing values accepted by keep, in input order. Nil input yields nil; callback panics propagate.
func Filter[T any](s []T, keep func(T) bool) []T {
	if s == nil {
		return nil
	}
	out := make([]T, 0, len(s))
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Map transforms values in order into a new slice; nil input yields nil and callback panics propagate.
func Map[T, U any](s []T, f func(T) U) []U {
	if s == nil {
		return nil
	}
	out := make([]U, len(s))
	for i, v := range s {
		out[i] = f(v)
	}
	return out
}

// Find returns the first matching value and true, or the zero value and false. It visits values in order and stops at the first match.
func Find[T any](s []T, match func(T) bool) (T, bool) {
	var out T
	found := false
	for _, v := range s {
		yes := match(v)
		if yes && !found {
			out = v
			found = true
		}
	}
	return out, found
}

// First returns the first value and true, or the zero value and false for an empty slice.
func First[T any](s []T) (T, bool) {
	if len(s) > 0 {
		return s[0], true
	}
	var zero T
	return zero, false
}

// Last returns the last value and true, or the zero value and false for an empty slice.
func Last[T any](s []T) (T, bool) {
	if len(s) > 0 {
		return s[len(s)-1], true
	}
	var zero T
	return zero, false
}
