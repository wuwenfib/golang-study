// HTTP 处理层：internal/ 内部包
package handler

import (
	"fmt"

	"example.com/project-structure/internal/service"
)

// Handler 处理请求（用控制台输出模拟 HTTP 响应）
type Handler struct {
	svc *service.UserService
}

func New(svc *service.UserService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) HandleGetUser(id int) {
	user, err := h.svc.GetUser(id)
	if err != nil {
		fmt.Printf("[handler] GET /users/%d → 错误: %v\n", id, err)
		return
	}
	fmt.Printf("[handler] GET /users/%d → %+v\n", id, user)
}
