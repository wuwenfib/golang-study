// 数据访问层：internal/ 内部包，外部模块无法 import
// 只有本模块内的代码可以使用
package repository

import "fmt"

// User 数据模型
type User struct {
	ID   int
	Name string
}

// Repository 模拟数据库访问
type Repository struct {
	db map[int]User
}

func New() *Repository {
	return &Repository{
		db: map[int]User{
			1: {ID: 1, Name: "Alice"},
			2: {ID: 2, Name: "Bob"},
		},
	}
}

func (r *Repository) FindByID(id int) (User, error) {
	user, ok := r.db[id]
	if !ok {
		return User{}, fmt.Errorf("user %d not found", id)
	}
	return user, nil
}
