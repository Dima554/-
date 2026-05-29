package store

import (
	"context"
	"database/sql"

	"gopkg.in/reform.v1"
)

type Querier interface {
	Inserter
	Deleter
	Selector
	Updater
}

type DBTXQuerier interface {
	Querier
	reform.DBTX
	WithContext(ctx context.Context) *reform.Querier // FUCK!!!
}

type DBTXContextQuerier interface {
	Querier
	reform.DBTXContext
}

type InsertUpdater interface {
	Inserter
	Updater
}

type Upserter interface {
	Upsert(reform.Struct, func(reform.Struct) string) error
	UpsertMulti(func(reform.Struct) string, ...reform.Struct) error
}

type Inserter interface {
	InsertMulti(...reform.Struct) error
	Insert(reform.Struct) error
}

type Deleter interface {
	DeleteFrom(reform.View, string, ...interface{}) (uint, error)
}

type Selector interface {
	SelectAllFrom(reform.View, string, ...interface{}) ([]reform.Struct, error)
	SelectOneTo(str reform.Struct, tail string, args ...interface{}) error
	FindAllFrom(reform.View, string, ...interface{}) ([]reform.Struct, error)
	FindByPrimaryKeyTo(record reform.Record, pk interface{}) error
}

type Updater interface {
	Update(record reform.Record) error
	UpdateView(str reform.Struct, columns []string, tail string, args ...interface{}) (uint, error)
	UpdateColumns(record reform.Record, columns ...string) error
}

type DBTXCtxQuerier interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	Querier
}
