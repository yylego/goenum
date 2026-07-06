// Package utils: Code generation string handling helpers
// Provides string formatting and quoting funcs used to build generated code
// Supports type conversion and quote handling within generated code
//
// utils: 代码生成的字符串处理工具
// 提供代码生成的字符串格式化和引用函数
// 支持生成代码的类型转换和引号处理
package utils

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// CodeString converts a value to its Go code string form
// Handles int and string types, quoting strings as needed
// Enum codes come from Go constants, so the value is always a basic type, not a struct
// Returns a snippet suitable to embed in generated code
//
// CodeString 将值转换为其 Go 代码字符串表示
// 处理 int 和 string 类型，按需给字符串加引号
// 枚举 code 来自 Go 常量，值必然是基本类型、不会是结构体（Go 常量不支持结构体）
// 返回适合嵌入生成代码的片段
func CodeString(v any) string {
	switch a := v.(type) {
	case int:
		return strconv.Itoa(a)
	case string:
		return WithQuotes(a)
	default:
		return fmt.Sprint(a)
	}
}

// WithQuotes wraps a string with double quotes
// Used to build quoted string literals in code
// Returns a quoted string to insert into code
//
// WithQuotes 用双引号包装字符串
// 用于生成代码中的引用字符串字面量
// 返回用于插入代码的引用字符串
func WithQuotes(s string) string {
	return `"` + s + `"`
}

// TrimQuotes removes surrounding double quotes from a string
// Used to extract raw string content from quoted literals
// Returns the unquoted string content
//
// TrimQuotes 从字符串中移除周围的双引号
// 用于从引用字面量中提取原始字符串内容
// 返回未引用的字符串内容
func TrimQuotes(s string) string {
	return strings.Trim(s, `"`)
}

// GetGenPosFuncMark gets position info to trace code generation
// Returns a string showing the source file and func that started generation
// Uses runtime.Caller to walk up the stack via the given frame count
//
// GetGenPosFuncMark 获取调用位置信息，用于追踪代码生成
// 返回字符串，显示触发生成的源文件和函数
// 使用 runtime.Caller 按指定帧数向上遍历调用栈
func GetGenPosFuncMark(skip int) string {
	pc, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return ""
	}
	filename := filepath.Base(file)

	funcInfo := runtime.FuncForPC(pc)
	if funcInfo == nil {
		return filename
	}
	funcName := filepath.Base(funcInfo.Name())
	return fmt.Sprintf("%s:%d -> %s", filename, line, funcName)
}
