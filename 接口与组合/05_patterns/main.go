// 常见接口模式：装饰器、函数实现接口、依赖解耦
// 对应文章第五节
//
// 运行：go run main.go

package main

import (
	"fmt"
	"strings"
	"time"
)

// ---- 装饰器模式 ----

type Request struct {
	Path   string
	Method string
}

type Response struct {
	Status int
	Body   string
}

type Handler interface {
	Handle(req *Request) *Response
}

// 真实处理器
type RealHandler struct{}

func (h *RealHandler) Handle(req *Request) *Response {
	return &Response{Status: 200, Body: fmt.Sprintf("OK: %s %s", req.Method, req.Path)}
}

// 日志装饰器：包裹任何 Handler，透明加日志
type LoggingHandler struct {
	inner Handler
}

func (h LoggingHandler) Handle(req *Request) *Response {
	start := time.Now()
	fmt.Printf("[LOG] → %s %s\n", req.Method, req.Path)
	resp := h.inner.Handle(req)
	fmt.Printf("[LOG] ← %d (%v)\n", resp.Status, time.Since(start))
	return resp
}

// 鉴权装饰器
type AuthHandler struct {
	inner Handler
	token string
}

func (h AuthHandler) Handle(req *Request) *Response {
	// 模拟：path 包含 "secret" 需要鉴权
	if strings.Contains(req.Path, "secret") && req.Method != h.token {
		fmt.Println("[AUTH] 鉴权失败")
		return &Response{Status: 401, Body: "Unauthorized"}
	}
	return h.inner.Handle(req)
}

// ---- 函数作为接口实现（HandlerFunc 模式）----

// HandlerFunc 是函数类型，实现了 Handler 接口
// 这样普通函数可以直接当 Handler 使用，无需定义结构体
type HandlerFunc func(req *Request) *Response

func (f HandlerFunc) Handle(req *Request) *Response {
	return f(req)
}

// ---- 用接口解耦依赖 ----

// 通知接口：Service 依赖接口而不是具体实现
type Notifier interface {
	Notify(userID int64, msg string) error
}

type OrderService struct {
	notifier Notifier
}

func NewOrderService(n Notifier) *OrderService {
	return &OrderService{notifier: n}
}

func (s *OrderService) PlaceOrder(userID int64, item string) error {
	fmt.Printf("[OrderService] 用户 %d 下单：%s\n", userID, item)
	return s.notifier.Notify(userID, fmt.Sprintf("您的订单 [%s] 已确认", item))
}

// 真实实现：SMS
type SMSNotifier struct{}

func (s SMSNotifier) Notify(userID int64, msg string) error {
	fmt.Printf("[SMS] 发送给用户 %d: %s\n", userID, msg)
	return nil
}

// 测试用 mock
type mockNotifier struct {
	calls []string
}

func (m *mockNotifier) Notify(userID int64, msg string) error {
	m.calls = append(m.calls, fmt.Sprintf("%d:%s", userID, msg))
	return nil
}

func main() {
	fmt.Println("=== 装饰器模式（洋葱模型）===")
	real := &RealHandler{}

	// 组合装饰器：从内到外：real → auth → logging
	handler := LoggingHandler{
		inner: AuthHandler{
			inner: real,
			token: "ADMIN",
		},
	}

	reqs := []*Request{
		{Path: "/api/users", Method: "GET"},
		{Path: "/api/secret/data", Method: "GET"},    // 鉴权失败
		{Path: "/api/secret/data", Method: "ADMIN"},  // 鉴权通过
	}
	for _, req := range reqs {
		resp := handler.Handle(req)
		fmt.Printf("  结果: %d %s\n\n", resp.Status, resp.Body)
	}

	fmt.Println("=== 函数作为接口实现（HandlerFunc）===")
	// 普通函数直接转为 Handler，无需定义结构体
	helloHandler := HandlerFunc(func(req *Request) *Response {
		return &Response{Status: 200, Body: "Hello, " + req.Path}
	})

	wrapped := LoggingHandler{inner: helloHandler} // 函数也能被装饰
	resp := wrapped.Handle(&Request{Path: "world", Method: "GET"})
	fmt.Println("  结果:", resp.Body)

	fmt.Println()
	fmt.Println("=== 接口解耦依赖 ===")
	// 生产环境用 SMS
	svc := NewOrderService(SMSNotifier{})
	svc.PlaceOrder(1001, "Go 编程书")

	fmt.Println()
	// 测试时用 mock，不发真实短信
	mock := &mockNotifier{}
	testSvc := NewOrderService(mock)
	testSvc.PlaceOrder(2001, "键盘")
	testSvc.PlaceOrder(2001, "鼠标")
	fmt.Printf("mock 记录了 %d 次通知：%v\n", len(mock.calls), mock.calls)
}
