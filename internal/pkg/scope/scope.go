package scope

import (
	"alice/internal/pkg/scope/search"

	"gorm.io/gorm"
)

// Paginate 分页查询
func Paginate(pageSize, pageIndex int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		offset := max((pageIndex-1)*pageSize, 0)
		return db.Offset(offset).Limit(pageSize)
	}
}

// Order 排序
func Order(value interface{}) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Order(value)
	}
}

// MakeCondition 条件查询
func MakeCondition(q interface{}) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		condition := &search.GormCondition{
			GormPublic: search.GormPublic{},
		}
		search.ResolveSearchQuery(search.Postgres, q, condition)
		for k, v := range condition.Where {
			db = db.Where(k, v...)
		}
		for k, v := range condition.Or {
			db = db.Or(k, v...)
		}
		for _, o := range condition.Order {
			db = db.Order(o)
		}
		return db
	}
}
