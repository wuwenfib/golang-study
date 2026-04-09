// 数学工具包：供测试演示使用
package math

import "errors"

// Add 两数之和
func Add(a, b int) int {
	return a + b
}

// Divide 除法，除以零返回 error
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Max 返回两数中较大值
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
