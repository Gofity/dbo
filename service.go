package dbo

import (
	"github.com/Gofity/dbo/pagination"
	"github.com/Gofity/dbo/scopes"
	"github.com/Gofity/gokit"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Range struct {
	Offset, Limit int
}

type Service[T any] struct{}

func (x *Service[T]) DB() *Instance { return nil }

func (x *Service[T]) Refresh(db *gorm.DB, data T) (err error) {
	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	// err = db.Find(gokit.Ptr(data)).Error

	return
}

func (x *Service[T]) Some(db *gorm.DB, offset, limit int) (value []T, err error) {
	return x.AllWithScope(db, []scopes.Scope{
		func(tx *gorm.DB) *gorm.DB { return tx.Offset(offset) },
		func(tx *gorm.DB) *gorm.DB { return tx.Limit(limit) },
	})
}

func (x *Service[T]) All(db *gorm.DB, extra ...Range) (value []T, err error) {
	value = make([]T, 0)

	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	if len(extra) > 0 {
		db = db.Offset(extra[0].Offset)
		db = db.Limit(extra[0].Limit)
	}

	err = db.Find(&value).Error

	return
}

func (x *Service[T]) AllWithScope(db *gorm.DB, scopeList []scopes.Scope) (value []T, err error) {
	db, err = x.DB().Get(O{DB: db, Scopes: scopeList})

	if err != nil {
		return
	}

	return x.All(db)
}

func (x *Service[T]) FindWithScopes(db *gorm.DB, scopeList []scopes.Scope) (value T, err error) {
	db, err = x.DB().Get(O{DB: db, Scopes: scopeList})

	if err != nil {
		return
	}

	var ref gokit.Ref[T]

	value = ref.New()

	result := db.Find(gokit.Ptr(value))

	if result.RowsAffected == 0 {
		value = ref.Zero()
	}

	err = result.Error

	return
}

func (x *Service[T]) Find(db *gorm.DB, id any) (value T, err error) {
	return x.FindBy(db, clause.PrimaryKey, id)
}

func (x *Service[T]) FindBy(db *gorm.DB, field string, data any) (value T, err error) {
	return x.FindWithScopes(db, []scopes.Scope{
		scopes.Where.Equal(scopes.FieldValue{Field: field, Value: data}),
	})
}

func (x *Service[T]) FindWhereLike(db *gorm.DB, field string, data any) (value T, err error) {
	return x.FindWithScopes(db, []scopes.Scope{
		scopes.Where.Like(scopes.FieldValue{Field: field, Value: data}),
	})
}

func (x *Service[T]) FindWhere(db *gorm.DB, conds ...any) (value T, err error) {
	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	var ref gokit.Ref[T]

	value = ref.New()

	result := db.Find(gokit.Ptr(value), conds...)

	if result.RowsAffected == 0 {
		value = ref.Zero()
	}

	err = result.Error

	return
}

// func (x *Service[T]) Find(db *gorm.DB, id any) (value T) {
// 	return
// }

func (x *Service[T]) PaginateWithScopes(db *gorm.DB, page uint, limit uint, scopeList []scopes.Scope) (value *pagination.Pagination[T], err error) {
	db, err = x.DB().Get(O{DB: db, Scopes: scopeList})

	if err != nil {
		return
	}

	return x.Paginate(db, page, limit)
}

func (x *Service[T]) Paginate(db *gorm.DB, page uint, limit uint) (value *pagination.Pagination[T], err error) {
	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	db = db.Session(&gorm.Session{})

	var engine pagination.Engine[*pagination.Pagination[T], T]

	return engine.Paginate(db, pagination.Options{
		Page:  int(page),
		Limit: int(limit),
	})
}

func (x *Service[T]) SearchWithScopes(db *gorm.DB, query *Search, scopeList []scopes.Scope) (value *pagination.Pagination[T], err error) {
	db, err = x.DB().Get(O{DB: db, Scopes: scopeList})

	if err != nil {
		return
	}

	return x.Search(db, query)
}

func (x *Service[T]) Search(db *gorm.DB, query *Search) (value *pagination.Pagination[T], err error) {
	return x.Paginate(db, query.Page, query.Limit)
}

func (x *Service[T]) Create(db *gorm.DB, data T, conflict ...clause.OnConflict) (err error) {
	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	for _, expr := range conflict {
		db = db.Clauses(expr)
	}

	err = db.Create(data).Error

	if err != nil {
		return
	}

	return x.Refresh(db, data)
}

func (x *Service[T]) Insert(db *gorm.DB, data []T, conflict ...clause.OnConflict) (err error) {
	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	if len(conflict) > 0 {
		db = db.Clauses(conflict[0])
	}

	return db.Create(data).Error
}

func (x *Service[T]) Update(db *gorm.DB, model T, columns []string, data any) (err error) {
	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	db = db.Model(gokit.Ptr(model))

	if len(columns) > 0 {
		db = db.Select(columns)
	}

	err = db.Updates(data).Error

	if err != nil {
		return
	}

	return x.Refresh(db, model)
}

func (x *Service[T]) Delete(db *gorm.DB, value any, conds ...any) (err error) {
	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	return db.Delete(value, conds...).Error
}

func (x *Service[T]) DeleteWithScopes(db *gorm.DB, model T, scopeList []scopes.Scope) (err error) {
	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	return db.Model(model).Delete(model).Error
}

func (x *Service[T]) DeletePermanently(db *gorm.DB, value any, conds ...any) (err error) {
	db, err = x.DB().Get(O{DB: db})

	if err != nil {
		return
	}

	return db.Unscoped().Delete(value, conds...).Error
}

func (x *Service[T]) DeletePermanentlyWithScopes(db *gorm.DB, model T, scopeList []scopes.Scope) (err error) {
	db, err = x.DB().Get(O{DB: db, Scopes: scopeList})

	if err != nil {
		return
	}

	return db.Model(model).Unscoped().Delete(model).Error
}

func (x *Service[T]) Count(db *gorm.DB) (count int64, err error) {
	return x.CountWithScopes(db, []scopes.Scope{})
}

func (x *Service[T]) CountWithScopes(db *gorm.DB, scopeList []scopes.Scope) (count int64, err error) {
	db, err = x.DB().Get(O{DB: db, Scopes: scopeList})

	if err != nil {
		return
	}

	var ref gokit.Ref[T]

	model := ref.New()

	err = db.Model(gokit.Ptr(model)).Count(&count).Error

	return
}

func (x *Service[T]) Sum(db *gorm.DB, column string) (value float64, err error) {
	return x.SumWithScopes(db, column, []scopes.Scope{})
}

func (x *Service[T]) SumWithScopes(db *gorm.DB, column string, scopeList []scopes.Scope) (value float64, err error) {
	db, err = x.DB().Get(O{DB: db, Scopes: append(scopeList, scopes.Sum(column))})

	if err != nil {
		return
	}

	var ref gokit.Ref[T]

	model := ref.New()

	err = db.Model(gokit.Ptr(model)).Scan(&value).Error

	return
}
