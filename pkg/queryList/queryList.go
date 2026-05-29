package queryList

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/lib/pq"
)

type BaseListRequestWithPagination[V any] struct {
	Filter     V
	Pagination PaginationRequest
}

type PaginationRequest struct {
	Page  int
	Limit int
}

func GetTailFromRequest(req interface{}) (string, []any) {
	rv := reflect.ValueOf(req)
	rt := reflect.TypeOf(req)

	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
		rt = rt.Elem()
	}

	if rv.Kind() != reflect.Struct {
		return "", nil
	}

	var (
		parts []string
		args  []any
	)

	for i := 0; i < rv.NumField(); i++ {
		fieldType := rt.Field(i)
		fieldVal := rv.Field(i)

		column := fieldType.Tag.Get("filter_request")
		if column == "" {
			continue
		}

		if fieldVal.Kind() == reflect.Ptr {
			if fieldVal.IsNil() {
				continue
			}
			fieldVal = fieldVal.Elem()
		}

		if fieldVal.IsZero() {
			continue
		}

		if fieldVal.Kind() == reflect.Slice || fieldVal.Kind() == reflect.Array {
			if fieldVal.Len() == 0 {
				continue
			}
			parts = append(parts, fmt.Sprintf("%s = ANY($%d)", column, len(args)+1))
			args = append(args, pq.Array(fieldVal.Interface()))
			continue
		}

		parts = append(parts, fmt.Sprintf("%s = $%d", column, len(args)+1))
		args = append(args, fieldVal.Interface())
	}

	return "WHERE " + strings.Join(parts, " AND "), args
}
