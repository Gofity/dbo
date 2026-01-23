package scopes

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Sum(column string) Scope {
	return func(db *gorm.DB) *gorm.DB {
		return db.Clauses(clause.Select{Expression: clause.Expr{
			SQL: "COALESCE(SUM(?), 0)",
			Vars: []any{clause.Column{
				Table: clause.CurrentTable,
				Name:  column,
			}},
			WithoutParentheses: true,
		}})
	}
}
