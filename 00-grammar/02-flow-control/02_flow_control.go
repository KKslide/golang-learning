package main

import (
	"fmt"
)

/*
感觉golang里面的额if-else都比较基础和简单
和js/ts/dart/其他语言没什么区别,简单浅读一下就好了, 注意一个点:
if后面可以跟一个句子,用来初始化局部变量,例如:
if a:=0; a<1 {...}
else {...}
好处就是这个变量的作用域是锁在if-else结构里面的

select关键字先不管
*/

func main() {
	fmt.Println("02 - 流程控制")

	mark_82 := 82
	fmt.Printf("mark_82: %v\n", getGrade(float64(mark_82)))

	// 还注意一个 range 关键字, 几乎所有可枚举的数据类型都可以range

	fmt.Println("\n range一个字符串string")
	for i, v := range "hello world" {
		fmt.Printf("index: %v, value: %v\n", i, v)
	}

	fmt.Println("\n range一个map")
	for k, v := range map[string]any{"name": "lykang", "age": 26} {
		fmt.Printf("key: %v, value: %v\n", k, v)
	}

	fmt.Println("\n range一个数组")
	for i, v := range []int{1, 2, 3, 4} {
		fmt.Printf("第%v个元素: %v\n", i, v)
	}

	// defer关键字, 类似js/ts中的setTimeout((){}, 0), 定时器

	defer fmt.Println("然后执行这条---222")
	fmt.Println("先执行这条---111")

	i := 0
	for ; i < 5; i++ {
		// defer fmt.Println()
	}
	defer fmt.Println(i)
	defer fmt.Println("看看这条执行顺序---333")
	// 我发现不管在哪里写defer, 都是从底部往上执行的(如果在同一个区块的话)

	// 这是一个倒序打印的方式
	backwardsPrint()
}

func getGrade(mark float64) string {
	// 经典: 分数等级
	var grade string

	switch {
	case mark >= 90:
		grade = "超优秀"
	case mark >= 80:
		grade = "优秀"
	case mark >= 70:
		grade = "良好"
	case mark >= 60:
		grade = "及格"
	default:
		grade = "不及格"
	}

	return grade
}

func backwardsPrint() {
	fmt.Println("这是一个倒序打印的方式")
	for i := 5; i < 10; i++ {
		defer fmt.Println(i)
	}
}
