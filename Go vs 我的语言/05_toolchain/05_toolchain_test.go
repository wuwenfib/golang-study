// 工具链演示：测试文件
// 运行：go test ./...  或  go test -v ./...
package main

import "testing"

func TestAdd(t *testing.T) {
	cases := []struct {
		a, b, want int
	}{
		{1, 2, 3},
		{0, 0, 0},
		{-1, 1, 0},
		{100, 200, 300},
	}

	for _, tc := range cases {
		got := Add(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("Add(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestMax(t *testing.T) {
	cases := []struct {
		a, b, want int
	}{
		{3, 5, 5},
		{10, 2, 10},
		{7, 7, 7},
	}

	for _, tc := range cases {
		got := Max(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("Max(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

// Benchmark 示例：go test -bench=. ./...
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(3, 4)
	}
}
