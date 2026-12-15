package main

import (
	"fmt"
	"regexp"
)

func factorial(b int) int {
	fmt.Println("b:", b)
	if b <= 1 {
		return 1
	}
	return b * factorial(b-1)
}
func Map[T, U any](in []T, f func(T) U) []U {
	out := make([]U, 0, len(in))
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}
func Filter[T any](in []T, keep func(T) bool) []T {
	out := make([]T, 0, len(in))
	for _, v := range in {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}
func Contains[T comparable](xs []T, target T) bool {
	for _, v := range xs {
		if v == target {
			return true
		}
	}
	return false
}

// func Contains[T any](xs []T, target T) bool {
// 	for _, v := range xs {
// 		if v == target { //invalid operation: v == target (incomparable types in type set) `T` 是`any` ，编译器只知道"T 可能是任何类型"，但 不是所有类型都支持`==` （比如`[]int` 切片就不能`==` ）。编译器无法保证你调用时传进来的类型能比较，所以直接拒绝编译。
// 			return true
// 		}
// 	}
// 	return false
// }

type Device struct {
	Name    string
	APCount int
}

func main() {
	fmt.Println(factorial(5))
	// b: 5
	// b: 4
	// b: 3
	// b: 2
	// b: 1
	// 120
	devices := []Device{
		{Name: "phone", APCount: 1},
		{Name: "table", APCount: 2},
		{Name: "pc", APCount: 3},
	}
	name := Map(devices, func(d Device) string {
		return d.Name
	})
	fmt.Println("name:", name)
	apCount := Map(devices, func(d Device) int {
		return d.APCount
	})
	fmt.Println("apCount:", apCount)

	outline := Filter(devices, func(d Device) bool {
		return d.APCount == 2
	})
	fmt.Println("outline:", outline)

	c := Contains(name, "phone")
	fmt.Println("c:", c)
	// name: [phone table pc]
	// apCount: [1 2 3]
	// outline: [{table 2}]
	// c: true

	re := regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)
	fmt.Println(re.MatchString("2026-09-28"))
	m := re.FindStringSubmatch("2026-09-28")
	fmt.Println(m[1], m[2], m[3])
	fmt.Println(re.FindStringSubmatch("hello"))
	fmt.Println(re.FindStringSubmatch("hello") == nil)
	// 	true
	// 2026 09 28
	//[]
	//true
}

/* ===== 验收评价（2026-10-08）=====
覆盖度：4/4 任务全覆盖（含选做）
  ✅ ① 泛型 Map[T,U any] + Filter[T any]：Device 切片跑通
     Map 两种用法：Device→string（提取 Name）、Device→int（提取 APCount）；Filter 筛选 APCount==2
  ✅ ② comparable 约束：Contains[T comparable]([]T, T) bool，用 name 切片查 "phone" → true
  ✅ ③ regexp 匹配日期 + 提取捕获组：MustCompile + MatchString + FindStringSubmatch，m[1]/m[2]/m[3] = 2026/09/28
  ✅ ④ 选做：Contains 换 any 约束 → 编译错误原文 + 中文解释留存（注释保留）

亮点：
  1. 选做实验注释保留了编译错误原文（invalid operation: v == target）+ 准确中文解释——约束的作用理解到位
  2. Map 两种用法演示了 T→U 可以是不同类型转换（Device→string 和 Device→int）
  3. 正则三步走齐：MatchString（验证）+ FindStringSubmatch（提取）+ m[1~3]（捕获组），完整链路

问题与建议：
  1. 第 8-9 行 factorial 的 fmt.Println("b:", b) 调试输出留在正式代码里——如为理解递归展开可保留，最终版建议去掉
  2. 第 42 行注释过长——编译错误原文 + 完整解释挤在一行，建议拆成多行（错误原文一行，解释一行）
  3. 正则部分未试 FindStringSubmatch("hello") 返回 nil 的情况（可选，非必须）

阶段 3 结业：ch21 递归、ch24 泛型、ch28 正则全部完成 → 阶段 3 四课全验收通过。
============================== */
