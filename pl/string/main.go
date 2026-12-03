package main

import (
	"fmt"
	"unicode/utf8"
	"unsafe"
	"strings"
)

func main() {
	// 读取 rune 字符数
	{
		s := "你好"

		fmt.Println(utf8.RuneCountInString(s))

		for i, r := range s {
			fmt.Printf("offset = %d, char = %c\n", i, r)
		}
	}

	// 截断字符
	{
		_ = func(s string, max int) string {
			count := 0
			for i := range s {
				if count == max {
					return strings.Clone(s[:i])
				}
				count++
			}
			return s
		}
	}

	// 零拷贝只读转换，适用于极端只读热路径
	{
		buf := []byte("GET /health")

		str := unsafe.String(unsafe.SliceData(buf), len(buf))
		raw := unsafe.Slice(unsafe.StringData(str), len(str))

		fmt.Println(str)
		fmt.Println(string(raw))
	}
}
