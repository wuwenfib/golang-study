// 接口最佳实践：小接口、消费方定义、接口后置
// 对应文章第四节
//
// 运行：go run main.go

package main

import (
	"errors"
	"fmt"
)

// ---- 小接口：单一职责 ----

// ✅ 正确：按职责拆分，每个接口只有 1-2 个方法
type UserFinder interface {
	FindByID(id int64) (*User, error)
}

type UserWriter interface {
	Save(u *User) error
	Delete(id int64) error
}

// ---- 消费方定义接口 ----

// User 数据模型（定义在共享的地方）
type User struct {
	ID   int64
	Name string
	Age  int
}

// BackupService 只需要保存功能 → 在消费方定义最小接口
// 这样 BackupService 不依赖任何具体的存储实现
type dataSaver interface {
	Save(u *User) error
}

type BackupService struct {
	store dataSaver
}

func NewBackupService(s dataSaver) *BackupService {
	return &BackupService{store: s}
}

func (b *BackupService) Backup(u *User) error {
	fmt.Printf("[BackupService] 备份用户 %s\n", u.Name)
	return b.store.Save(u)
}

// ---- 具体实现（不知道 BackupService 的存在）----

type InMemoryStore struct {
	data map[int64]*User
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{data: make(map[int64]*User)}
}

func (s *InMemoryStore) Save(u *User) error {
	s.data[u.ID] = u
	fmt.Printf("[InMemoryStore] 保存用户 id=%d\n", u.ID)
	return nil
}

func (s *InMemoryStore) FindByID(id int64) (*User, error) {
	u, ok := s.data[id]
	if !ok {
		return nil, fmt.Errorf("user %d not found", id)
	}
	return u, nil
}

func (s *InMemoryStore) Delete(id int64) error {
	delete(s.data, id)
	return nil
}

// InMemoryStore 自动满足 UserFinder、UserWriter、dataSaver，无需声明

// ---- 测试时 mock 极其简单 ----

type mockSaver struct {
	saved []*User
	err   error
}

func (m *mockSaver) Save(u *User) error {
	if m.err != nil {
		return m.err
	}
	m.saved = append(m.saved, u)
	return nil
}

// ---- 接口后置：先具体类型，需要时再提取 ----

// 当只有一个实现时，直接用具体类型，不要过早抽象
type EmailSender struct {
	host string
	port int
}

func (e *EmailSender) Send(to, subject, body string) error {
	fmt.Printf("[EmailSender] 发送邮件给 %s: %s\n", to, subject)
	return nil
}

// 当需要测试/多实现时，再提取接口
type Sender interface {
	Send(to, subject, body string) error
}

func main() {
	fmt.Println("=== 小接口 + 消费方定义 ===")
	store := NewInMemoryStore()
	svc := NewBackupService(store) // InMemoryStore 自动满足 dataSaver

	users := []*User{
		{ID: 1, Name: "Alice", Age: 30},
		{ID: 2, Name: "Bob", Age: 25},
	}
	for _, u := range users {
		svc.Backup(u)
	}

	fmt.Println()
	fmt.Println("=== 测试时用 mock（极简）===")
	mock := &mockSaver{}
	testSvc := NewBackupService(mock)
	testSvc.Backup(&User{ID: 99, Name: "Test"})
	fmt.Printf("mock 保存了 %d 个用户\n", len(mock.saved))

	// 测试失败场景
	mock.err = errors.New("存储已满")
	err := testSvc.Backup(&User{ID: 100, Name: "Overflow"})
	fmt.Println("失败场景 error:", err)

	fmt.Println()
	fmt.Println("=== InMemoryStore 同时满足多个接口 ===")
	var finder UserFinder = store
	var writer UserWriter = store
	writer.Delete(1)
	_, err = finder.FindByID(1)
	fmt.Println("删除后查找:", err)

	u, err := finder.FindByID(2)
	if err == nil {
		fmt.Printf("找到: %+v\n", u)
	}
}
