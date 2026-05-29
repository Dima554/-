package baseUniversalManager

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/skakunma/FishermanTrail/pkg/cache"
	"github.com/skakunma/FishermanTrail/pkg/helpers"
	"github.com/skakunma/FishermanTrail/pkg/queryList"
	"github.com/skakunma/FishermanTrail/pkg/store"
	"gopkg.in/reform.v1"
)

type UniversalRetriever[K comparable, V Object] struct {
	Slave  store.DBTXQuerier
	Master store.DBTXQuerier
	View   reform.View
	Cache  cache.Cache[K, V]
}

type Object interface {
	reform.Struct
	reform.Record
}

type UniversalManagerInterface[K comparable, V Object] interface {
	CreateRetrieve(ctx context.Context, model V) error
	GetOneRetrieve(ctx context.Context, id K, model V) error
	UpdateRetrieve(ctx context.Context, model V) error
	GetAllRecords(ctx context.Context) ([]V, error)
	GetModelsPkByColumn(ctx context.Context, column string, mustValue []string) ([]K, error)
	UpdateRecords(ctx context.Context, column, newValue string, pks []K) error
	CreateRecordsRetrieve(ctx context.Context, models ...V) error
	GetCountRecords(ctx context.Context, tail string, args ...interface{}) (int, error)
	GetRecordsWithTail(ctx context.Context, tail string, args ...interface{}) ([]V, error)
	GetRecordsWithPagination(ctx context.Context, pagination *queryList.PaginationRequest, tail string, args ...interface{}) ([]V, int, error)
}

func NewUniversalManager[K comparable, V Object](Master, Slave store.DBTXQuerier, View reform.View, Cache cache.Cache[K, V]) *UniversalRetriever[K, V] {
	return &UniversalRetriever[K, V]{
		Slave:  Slave,
		Master: Master,
		View:   View,
		Cache:  Cache,
	}
}

func (r *UniversalRetriever[K, V]) CreateRetrieve(ctx context.Context, model V) error {
	err := r.Master.WithContext(ctx).Insert(model)

	if err != nil {
		return err
	}

	return err
}

func (r *UniversalRetriever[K, V]) CreateRecordsRetrieve(ctx context.Context, models ...V) error {
	var modelsStruct = make([]reform.Struct, len(models))

	for i, model := range models {
		modelsStruct[i] = model // fucking go
	}

	err := r.Master.WithContext(ctx).InsertMulti(modelsStruct...)
	if err != nil {
		return err
	}
	return nil
}

func (r *UniversalRetriever[K, V]) GetCountRecords(ctx context.Context, tail string, args ...interface{}) (int, error) {
	var count int

	err := r.Slave.WithContext(ctx).QueryRow("SELECT COUNT(*) FROM "+r.View.Name()+" "+tail, args...).Scan(&count)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}

	return count, nil
}

func (r *UniversalRetriever[K, V]) GetOneRetrieve(ctx context.Context, id K, model V) error {

	if r.Cache != nil {
		val, ok, _ := r.Cache.Get(ctx, id)
		if ok {
			model = val
			return nil
		}
	}

	err := r.Slave.WithContext(ctx).FindByPrimaryKeyTo(model, id)
	if err != nil {
		return err
	}
	if r.Cache != nil {
		_ = r.Cache.Set(ctx, id, model, 0)
	}

	return nil
}

func (r *UniversalRetriever[K, V]) UpdateRetrieve(ctx context.Context, model V) error {
	var err error

	err = r.Master.WithContext(ctx).Update(model)

	return err
}

func (r *UniversalRetriever[K, V]) UpdateRecords(ctx context.Context, column, newValue string, pks []K) error {
	if r.Cache != nil {
		for _, v := range pks {
			_ = r.Cache.Delete(ctx, v)
		}
	}

	var model V
	table := model.Table()
	pkName, err := r.GetPKName()
	if err != nil {
		return fmt.Errorf("Error in get pk: %s", err)
	}

	if len(pks) == 0 {
		return nil
	}

	updateQuery := fmt.Sprintf(
		"UPDATE %s SET %s = $1 WHERE %s IN ("+helpers.MakeConditionsArray(len(pks), 2)+")",
		table.Name(),
		column,
		pkName)

	var args []interface{}
	args = append(args, newValue)

	for _, v := range pks {
		args = append(args, v)
	}

	_, err = r.Master.WithContext(ctx).Query(updateQuery, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *UniversalRetriever[K, V]) GetPKName() (string, error) {
	var model V
	table := model.Table()
	pkIdx := table.PKColumnIndex()
	columns := table.Columns()

	if len(columns) < int(pkIdx) {
		return "", fmt.Errorf("Error columns len letter than pkIdx")
	}

	return columns[pkIdx], nil
}

func (r *UniversalRetriever[K, V]) GetModelsPkByColumn(ctx context.Context, column string, values []string) ([]K, error) {
	var model V
	var records []K
	pkName, err := r.GetPKName()
	if err != nil {
		return records, fmt.Errorf("Error in get pk: %s", err)
	}

	table := model.Table()

	selectQuery := fmt.Sprintf("SELECT %s FROM %s WHERE %s IN ("+helpers.MakeConditionsArray(len(values), 1)+")", pkName, table.Name(), column)

	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}

	rows, err := r.Slave.WithContext(ctx).Query(selectQuery, args...)
	if err != nil {
		return records, err
	}

	defer rows.Close()

	for rows.Next() {
		var pk K
		if err := rows.Scan(&pk); err != nil {
			return records, fmt.Errorf("scan pk: %w", err)
		}
		records = append(records, pk)
	}

	if err := rows.Err(); err != nil {
		return records, err
	}

	return records, nil

}

func (r *UniversalRetriever[K, V]) GetAllRecords(ctx context.Context) ([]V, error) {
	result, err := r.Slave.WithContext(ctx).SelectAllFrom(r.View, "")
	if err != nil {
		return nil, err
	}

	items := make([]V, len(result))
	for i, v := range result {
		items[i] = v.(V)
	}
	return items, nil
}

func (r *UniversalRetriever[K, V]) GetRecordsWithTail(ctx context.Context, tail string, args ...interface{}) ([]V, error) {
	result, err := r.Slave.WithContext(ctx).SelectAllFrom(r.View, tail, args...)
	if err != nil {
		return nil, err
	}

	items := make([]V, len(result))
	for i, v := range result {
		items[i] = v.(V)
	}

	return items, nil
}

func (r *UniversalRetriever[K, V]) GetRecordsWithPagination(
	ctx context.Context,
	pagination *queryList.PaginationRequest,
	tail string,
	args ...interface{},
) ([]V, int, error) {

	if pagination.Page <= 0 {
		pagination.Page = 1
	}
	if pagination.Limit <= 0 || pagination.Limit > 100 {
		pagination.Limit = 20
	}

	total, err := r.GetCountRecords(ctx, tail, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total count: %w", err)
	}

	offset := (pagination.Page - 1) * pagination.Limit
	paginatedTail := fmt.Sprintf("%s LIMIT %d OFFSET %d", tail, pagination.Limit, offset)

	records, err := r.GetRecordsWithTail(ctx, paginatedTail, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get records: %w", err)
	}

	return records, total, nil
}
