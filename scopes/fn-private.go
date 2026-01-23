package scopes

import (
	"gorm.io/gorm/clause"
)

func Table(tbl ...any) clause.Table {
	if len(tbl) > 0 {
		switch v := tbl[0].(type) {
		case clause.Table:
			return v

		case string:
			return clause.Table{
				Name: v,
			}
		}
	}

	return clause.Table{
		Name: clause.CurrentTable,
	}
}

func Column(column any) clause.Column {
	switch v := column.(type) {
	case clause.Column:
		return v

	case string:
		return clause.Column{
			Table: clause.CurrentTable,
			Name:  v,
		}
	}

	return clause.Column{
		Table: clause.CurrentTable,
	}
}
