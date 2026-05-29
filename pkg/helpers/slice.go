package helpers

func DeletePtrFromSlice[T any](slice []*T) []T {
	var result = make([]T, len(slice))
	for i, item := range slice {
		result[i] = *item
	}
	return result
}

func SliceToMap[K comparable, V any, L any](getKeyFunc func(L) K, getValueFunc func(L) V, slice []L) map[K]V {
	var result = make(map[K]V)

	for _, item := range slice {
		result[getKeyFunc(item)] = getValueFunc(item)
	}

	return result
}

func ToAnySlice[V any](records []V) []interface{} {
	var result []interface{}
	for _, record := range records {
		result = append(result, record)
	}
	return result
}
