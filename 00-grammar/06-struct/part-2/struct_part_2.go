package main

import (
	"fmt"
)

func main() {
	fmt.Println("part 2 匿名字段, 内嵌结构体")

	type fristS struct {
		in1 int
		in2 int
	}

	type secondS struct {
		b      int
		c      float64
		int    // 匿名字段
		fristS // 匿名字段.. 这个就算是内嵌结构体吗??
	}

	sec := new(secondS)
	sec.b = 3
	sec.c = 0.14
	sec.int = 520
	sec.in1 = 5
	sec.in2 = 20

	fmt.Println(*sec)

	// 内嵌结构体
	type A struct {
		ax, ay int
	}

	type B struct {
		A
		bx, by float64
	}

	b := B{A{1, 2}, 3.0, 0.14}
	fmt.Println(b, b.ax, b.A)

	// 字段冲突
	// type objA struct {
	// 	a int
	// }
	// type objB struct {
	// 	a,b int
	// }
	// type objC struct {
	// 	objA; objB
	// }
	// var c C
	// fmt.Println(objC)

	// 用户自定义类型
	type user struct {
		name       string
		email      string
		id         int
		privileged bool
	}

	type admin struct {
		person user
		level  string
	}

	lykang := user{
		name:       "lykang",
		email:      "kangyouknowwho@qq.com",
		id:         001,
		privileged: true,
	}

	boss := admin{
		person: lykang,
		level:  "boss",
	}

	fmt.Println(boss)
	fmt.Printf("%+v\n", boss)
	fmt.Printf("%#v\n", boss)
}
