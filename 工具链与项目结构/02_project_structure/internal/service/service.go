// 业务逻辑层：internal/ 内部包
package service

import (
	"fmt"

	"example.com/project-structure/internal/repository"
)

// UserService 封装用户业务逻辑
type UserService struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *UserService {
	return &UserService{repo: repo}
}

// GetUser 获取用户，附加业务规则
func (s *UserService) GetUser(id int) (repository.User, error) {
	if id <= 0 {
		return repository.User{}, fmt.Errorf("invalid user id: %d", id)
	}
	return s.repo.FindByID(id)
}
