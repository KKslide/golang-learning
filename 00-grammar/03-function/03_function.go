package main

import (
	"fmt"
)

/*
golang的「函数」和「方法」是不同的概念, 和其他主流编程语言不通
后面看到struct和methods的时候再好好区分

格式:
func 函数名(参数1 类型, 参数2 类型, ...) (返回值1 类型, 返回值2 类型, ...) {
	// 逻辑代码
	return 返回值1, 返回值1, ...
}

函数和函数不能嵌套?? 没有重载, 没有默认参数..

单个/多个返回值, emmm 略过

函数作为参数有限定规则, 要求函数的返回值个数/类型/顺序 和参数要一致
*/

/** =======part-1========= **/
// 匿名函数也可以是参数
func pipe(ff func() int) int {
	return ff()
}

// 这个是定义函数类型的意思, 也就是函数作为类型
type FormatFunc func(s string, x, y int) string

// 这里接收4个参数
func format(ff FormatFunc, s string, x, y int) string {
	return ff(s, x, y)
}

/** ====================== **/

/** =======part-2========= **/
// 参数作为一个类型
type boolFunc func(int) bool

func isOdd(v int) bool  { return v%2 != 0 }
func isEven(v int) bool { return v%2 == 0 }
func filter(slice []int, f boolFunc) []int {
	var result []int
	for _, value := range slice {
		if f(value) {
			result = append(result, value)
		}
	}
	return result
}

/** ====================== **/

/** =======part-3========= **/
// 可变参数, 也就是参数数量不确定
func minOrMax(m string, a ...int) int {
	if len(a) == 0 {
		return 0
	}

	// 这里用switch来替换if-else更优雅
	switch m {
	case "max":
		max := a[0]
		for _, v := range a {
			if v > max {
				max = v
			}
		}
		return max
	case "min":
		min := a[0]
		for _, v := range a {
			if v < min {
				min = v
			}
		}
		return min
	default:
		return -1
	}
}

// 可变参数的其他应用:
func fn1(arr ...int) {
	fn2(arr...)
	fmt.Println("")
	fn3(arr)
}
func fn2(arr ...int) {
	// 接受参数的时候被扩展了:
	for _, v := range arr {
		fmt.Printf("%v", v)
	}
}
func fn3(arr []int) {
	// 使用原始类型的参数:
	for _, v := range arr {
		fmt.Printf("%v\n", v)
	}
}

/** ====================== **/

/** =======part-4========= **/
// 匿名函数和闭包
// 先用匿名函数计算一个1-100的累加
func fPlus() int {
	sum100 := func(num int) int {
		sum := 1
		for v := range num {
			sum += v
		}
		return sum
	}(100)
	return sum100
}

// 再来一个golang版本的“闭包”
func Add() func(b int) int {
	return func(b int) int {
		return b * 2
	}
}

func Add2(a int) func(b int) int {
	return func(b int) int {
		return a + b
	}
}

/** ====================== **/

func main() {
	fmt.Println("03 - Function")

	/** =======part-1========= **/
	// 匿名函数也可以是参数
	s1 := pipe(func() int { return 100 })

	// 这里和上面定义的一样接收4个参数
	s2 := format(func(s string, x, y int) string {
		return fmt.Sprintf(s, x, y)
	}, "%v, %v\n", 10, 20)

	fmt.Println(s1, s2)
	/** ====================== **/

	/** =======part-2========= **/
	// 参数作为一个类型
	n := 10
	slices := make([]int, n)
	for i := range slices {
		slices[i] = i
	}
	fmt.Println(slices)
	odds := filter(slices, isOdd)
	evens := filter(slices, isEven)
	fmt.Println("odds:", odds)
	fmt.Println("evens:", evens)
	/** ====================== **/

	/** =======part-3========= **/
	// 可变参数, 也就是参数数量不确定
	// 手动填写参数
	age := minOrMax("min", 28, 30, 33, 29)
	fmt.Println("最小年龄是: ", age)
	// 填入数组
	ageArr := []int{28, 30, 33, 29}
	age = minOrMax("max", ageArr...)
	fmt.Println("最大年龄是: ", age)

	// 可变参数,可以展开也可以直接用
	fn1(ageArr...)
	/** ====================== **/

	/** =======part-4========= **/
	// 匿名函数和闭包
	fmt.Println("\n", fPlus())
	fmt.Println("查看闭包函数Add:", Add()(2))
	fmt.Println("查看闭包函数Add2:", Add2(3)(3))

	/** ====================== **/
}

// 关于嵌套
// 不允许
// func outter() { func inner() {} }
// 允许
// func outter() { inner := func() {} }
// 允许
// func outter2() { func(){}() }

// 函数作为参数
// func paramFn(b,c int) (int, int, int)
// func actualFn(a,b,c int) (int, int)
// var x =1
// var y =2
// func actualFn(paramFn(x,y))
