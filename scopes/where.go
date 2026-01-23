package scopes

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FieldValue struct{ Field, Value any }
type FieldValues struct{ Field, Values []any }

type xWhere struct{}

func (x *xWhere) Equal(entries ...FieldValue) Scope {
	return func(db *gorm.DB) *gorm.DB {
		conds := []clause.Expression{}

		for _, entry := range entries {
			conds = append(conds, clause.Eq{
				Column: Column(entry.Field),
				Value:  entry.Value,
			})
		}

		return db.Clauses(conds...)
	}
}

func (x *xWhere) NotEqual(entries ...FieldValue) Scope {
	return func(db *gorm.DB) *gorm.DB {
		conds := []clause.Expression{}

		for _, entry := range entries {
			conds = append(conds, clause.Neq{
				Column: Column(entry.Field),
				Value:  entry.Value,
			})
		}

		return db.Clauses(conds...)
	}
}

func (x *xWhere) In(entries ...FieldValues) Scope {
	return func(db *gorm.DB) *gorm.DB {
		conds := []clause.Expression{}

		for _, entry := range entries {
			conds = append(conds, clause.IN{
				Column: Column(entry.Field),
				Values: entry.Values,
			})
		}

		return db.Clauses(conds...)
	}
}

func (x *xWhere) NotIn(entries ...FieldValues) Scope {
	return func(db *gorm.DB) *gorm.DB {
		conds := []clause.Expression{}

		for _, entry := range entries {
			conds = append(conds, clause.IN{
				Column: Column(entry.Field),
				Values: entry.Values,
			})
		}

		return db.Clauses(clause.Not(conds...))
	}
}

func (x *xWhere) Like(entries ...FieldValue) Scope {
	return func(db *gorm.DB) *gorm.DB {
		conds := []clause.Expression{}

		for _, entry := range entries {
			conds = append(conds, clause.Like{
				Column: Column(entry.Field),
				Value:  entry.Value,
			})
		}

		return db.Clauses(conds...)
	}
}

func (x *xWhere) NotLike(entries ...FieldValue) Scope {
	return func(db *gorm.DB) *gorm.DB {
		conds := []clause.Expression{}

		for _, entry := range entries {
			conds = append(conds, clause.Like{
				Column: Column(entry.Field),
				Value:  entry.Value,
			})
		}

		return db.Clauses(clause.Not(conds...))
	}
}

var Where xWhere
