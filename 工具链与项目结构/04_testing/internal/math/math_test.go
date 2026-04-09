// go test 演示：Table-Driven Tests + Benchmark
// 对应文章第四节
//
// 运行所有测试：
//   go test ./...
//
// 显示详细输出：
//   go test -v ./...
//
// 竞态检测：
//   go test -race ./...
//
// 覆盖率：
//   go test -cover ./...
//   go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out
//
// Benchmark：
//   go test -bench=. -benchmem ./...

package math

import "testing"

// ---- Table-Driven Tests ----

func TestAdd(t *testing.T) {
	cases := []struct {
		name string
		a, b int
		want int
	}{
		{"正数相加", 2, 3, 5},
		{"含零", 0, 5, 5},
		{"两负数", -1, -2, -3},
		{"正负相加", 10, -3, 7},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Add(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("Add(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	cases := []struct {
		name    string
		a, b    float64
		want    float64
		wantErr bool
	}{
		{"正常除法", 10, 2, 5, false},
		{"被除数为零", 0, 5, 0, false},
		{"除以零", 10, 0, 0, true},
		{"小数结果", 7, 2, 3.5, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Divide(tc.a, tc.b)
			if (err != nil) != tc.wantErr {
				t.Errorf("Divide(%v, %v) error = %v, wantErr %v",
					tc.a, tc.b, err, tc.wantErr)
				return
			}
			if !tc.wantErr && got != tc.want {
				t.Errorf("Divide(%v, %v) = %v, want %v",
					tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestMax(t *testing.T) {
	cases := []struct {
		name string
		a, b int
		want int
	}{
		{"左边大", 10, 3, 10},
		{"右边大", 2, 8, 8},
		{"相等", 5, 5, 5},
		{"含负数", -1, -3, -1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Max(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("Max(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// ---- Benchmark ----

func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(2, 3)
	}
}

func BenchmarkDivide(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Divide(10, 3)
	}
}
