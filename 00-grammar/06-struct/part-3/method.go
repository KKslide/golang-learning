package main

import (
	"fmt"
	"time"
)

/*
	「方法」是一种特殊类型的「函数」, 它是作用在接收者(receiver)上的函数

	方法的定义:
		func (接收者 接收者类型) 方法名(参数) 返回值 { ... }

	有点面向对象里面 this 的意思了
*/

/* ======== 结构体 ======== */
type TwoInts struct {
	a, b int
}

func (tn *TwoInts) AddThem() int {
	return tn.a + tn.b
}

func (tn *TwoInts) AddToParam(param int) int {
	return tn.a + tn.b + param
}

/* ======================= */

/* ======== 非结构体 ======== */
type IntList []int

var arr IntList

func (arr IntList) Sum() (s int) {
	for _, v := range arr {
		s += v
	}
	return s
}

/* ========================= */

/* ======== 别名 ======== */
type myTime struct {
	time.Time
}

func (t myTime) first4Chars() string {
	return t.Time.String()[0:4]
}

/* ========================= */

/* ======== 工厂方式创建结构体 ======== */
type File struct {
	id   int
	name string
}

func NewFile(fd int, name string) *File {
	if fd < 0 {
		return nil
	}
	return &File{fd, name}
}

/* ======== go语言多重继承, 结构体嵌入 ======== */
type Camera struct{}

func (c *Camera) TakeAPicture() string {
	return "拍照"
}

type Phone struct{}

func (p *Phone) Call() string {
	return "打电话"
}

type CameraPhone struct {
	Camera
	Phone
}

/* ================================= */

func main() {
	fmt.Println("golang - 方法!!!")

	nums := new(TwoInts)
	nums.a = 10
	nums.b = 20
	fmt.Println(nums.AddThem())
	fmt.Println(nums.AddToParam(30))

	other_nums := &TwoInts{30, 40}
	fmt.Println(other_nums.AddThem())
	fmt.Println(other_nums.AddToParam(50))

	/* ======== 非结构体 ======== */
	arr = IntList{1, 2, 3}
	fmt.Println(arr, arr.Sum())
	/* ========================= */

	/* ======== 别名 ======== */
	m := myTime{time.Now()}
	fmt.Println(m)
	fmt.Println(m.String())
	fmt.Println(m.first4Chars())
	/* ========================= */

	/* ======== 工厂方式创建结构体 ======== */
	f := NewFile(001, "./001_file.txt")
	fmt.Println("查看文件===>>>", *f)
	/* ================================= */

	/* ======== go语言多重继承, 结构体嵌入 ======== */
	new_phone := &CameraPhone{}
	fmt.Println(new_phone.TakeAPicture())
	fmt.Println(new_phone.Call())
	/* ================================= */
}
