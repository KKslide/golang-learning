/*
接口与反射 学习笔记
==================
1. 接口 = 插座 / 招聘要求: 不关心"你是谁", 只看"你会不会这些方法"; 描述的是能力, 不是身份.
2. 隐式实现: 不用写 implements, 只要方法名, 参数, 返回值完全一样, 就自动算实现了接口.
3. 接口赋值: 具体类型 -> 接口 是"装箱"; 接口 -> 接口 是"大要求装进小要求"(方法多的接口可以赋给方法少的接口).
4. 空接口 interface{} (别名 any) = 万能收纳盒: 没有任何方法要求, 什么类型都能装.
5. 类型断言 / type switch: 把盒子里的东西认回原来的类型; v, ok := x.(T) 安全, x.(T) 失败会 panic.
6. 方法集: 指针接收者 *T 的方法集包含 T 和 *T 的方法; 值接收者 T 的方法集只包含 T 的方法.
7. fmt.Stringer: 实现了 String() string 的类型, fmt.Println 会自动调用它 (像递名片, 对方直接念名片上的字).
8. 反射 reflect: 运行时的透视镜. TypeOf 看类型, ValueOf 看值, Kind 看底层种类; CanSet 要求值可寻址, 一般用 ValueOf(&x).Elem() 再改.
*/

package main

import (
	"fmt"
	"reflect"
)

/*
	接口写法:
		type 接口名字 interface {
			方法名1(参数) 返回类型
			方法名2(参数) 返回类型
			....
		}
	书上说 [接口名字] 是一个接口类型, 如果接口里面只有一个方法的话,
	按照约定, 接口名字就像英文一样加一个[e]r来取命名, 像是:
	Printer, Writer, Reader... 这种
*/

// ======== 简单实现一个接口 ========

type Shaper interface {
	GetArea() float32
	SayHi() string
}

type Square struct {
	name string
	side float32
}

func (sq *Square) GetArea() float32 {
	return sq.side * sq.side
}

func (sq *Square) SayHi() string {
	return "Hi Suckers!!!"
}

type Rectangle struct {
	width, height float32
}

// 像下面这么些的话是不行的, 多了一个name参数, 然后和接口参数不符合, 又不能像ts那样用问好来做区分,,,很讨厌
// mark 解释: 接口只认方法签名(名字, 参数, 返回值)完全一致, 多一个参数就不算实现; Go 没有可选参数, 想带额外信息只能改接口或换个方法名.
// func (r *Rectangle) GetArea(n string) (area float32) {
// 	name := n
// 	fmt.Println("查看这个name是什么", name)
// 	area = r.width * r.height
// 	return area
// }

func (r *Rectangle) GetArea() (area float32) {
	area = r.width * r.height
	return area
}

func (r *Rectangle) SayHi() string {
	return "just a rectangle"
}

// ===============================

// ======== 再次实现一个接口 ========

type stockPositioin struct {
	ticker     string
	sharePrice float32
	count      float32
}

func (s stockPositioin) getValue() float32 {
	return s.sharePrice * s.count
}

type car struct {
	make   string
	model  string
	prince float32
}

func (c car) getValue() float32 {
	return c.prince
}

// 定义公共接口, 当作函数的参数使用
type valuable interface {
	getValue() float32
}

func showValue(name string, asset valuable) {
	fmt.Println(name, "资产价值: ", asset.getValue())

	// v, ok := asset.(*car)
	// // fmt.Println("ok==>>>>", ok)
	// if ok {
	// 	fmt.Println(v.model)
	// }

	// 上面这样写不够漂亮, 优化一下:
	switch v := asset.(type) {
	case *car:
		fmt.Println("车子型号:", v.model)
	case *stockPositioin:
		fmt.Println("股票名称:", v.ticker)
	default:
		fmt.Println("没有名字")
	}

}

// ===============================

// ======== 任意类型 any 与 type switch (类型开关) ========

// 在golang, 任意类型切片写法: []interface{}
// 任意类型的数组: []any
// func classifier(items ...interface{}) { // 这个是老写法
func classifier(items ...any) {
	for i, x := range items {
		switch x.(type) {
		case bool:
			fmt.Printf("参数%v的类型是 bool", i)
		case float64:
			fmt.Printf("参数%v的类型是 float64 \n", i)
		case int64:
			fmt.Printf("参数%v的类型是 int64 \n", i)
		case nil:
			fmt.Printf("参数%v的类型是 nil \n", i)
		case string:
			fmt.Printf("参数%v的类型是 string \n", i)
		default:
			fmt.Printf("参数%v类型未知 \n", i)
		}
	}
}

// ===============================

// ======== 接口赋值 ========
/*
涉及多态、解耦、标准库调用、依赖注入或单元测试，就一定会发生接口赋值。
Go 里的接口赋值主要分两类：
具体类型 → 接口类型：如 var r io.Reader = os.Stdin
接口类型 → 接口类型：如 var r io.Reader = rw（rw 是 io.ReadWriter）
*/
type Integer int

func (a Integer) Less(b Integer) bool {
	return a < b
}
func (a *Integer) Adder(b Integer) {
	*a += b
}

type LessAdder interface {
	Less(b Integer) bool
	Adder(b Integer)
}

var a Integer = 1
var b LessAdder = &a

// var b LessAdder = a

// ===============================

// ======== Stringer 接口与空接口赋值 ========

// 再懵逼一次...
/* mark 解释:
- 这段是给下面反射做铺垫. 结构体加了 String() 方法, 就自动满足了 fmt.Stringer 接口, 所以后面 fmt.Println 会自动调用它, 打印出 "I - Love - Golang".
- 就像任何人递名片都会被收下: interface{} (any) 就是一只什么都能装的收纳盒.
*/
type NotKnownType struct {
	s1, s2, s3 string
}

func (n NotKnownType) String() string {
	return n.s1 + " - " + n.s2 + " - " + n.s3
}

// 这一步又是什么操作?? 把一个结构体的实例赋值到一个接口上emmm
/* mark 解释:
- 这不是把结构体"变成"接口, 而是把值装进接口这个万能盒子: interface{} 不要求任何方法, 所以任何类型都满足它, 就像任何东西都能放进快递箱.
- 真正起效果的是 String() 方法: 它让 NotKnownType 变成 fmt.Stringer, fmt.Println 一收到就会自动调用它.
*/
var secret interface{} = NotKnownType{"I", "Love", "Golang"}

func main() {
	fmt.Println("07 - 接口与反射")

	// ======== 简单实现一个接口 (Shaper) ========
	sq := &Square{"", 5}
	fmt.Println(sq)

	// 使用/实现一个接口
	// 方式1:
	var area_1 Shaper = sq
	fmt.Println(area_1.GetArea())
	// 方式2:
	area_2 := Shaper(sq)
	fmt.Println(area_2.GetArea())
	// 方式3:
	area_3 := sq
	fmt.Println(area_3.GetArea())

	rec := &Rectangle{3, 3}
	rec_area := Shaper(rec)
	fmt.Println("查看矩形面积:", rec_area.GetArea())
	// ===============================

	// ======== 再次实现一个接口 ========
	value_of_the_stock := &stockPositioin{"一只股票", 100, 1}
	value_of_the_car := &car{"特斯拉", "Model3", 99}
	showValue("股票", value_of_the_stock)
	showValue("车子", value_of_the_car)
	// ===============================

	// ======== 任意类型 any 与 type switch (类型开关) ========
	getType := func(item any) reflect.Type {
		return reflect.TypeOf(item)
	}
	fmt.Println(getType(123), getType(int64(123)))

	var anyArr []any
	anyArr = append(anyArr, "abc")
	anyArr = append(anyArr, int64(123))
	anyArr = append(anyArr, nil)
	anyArr = append(anyArr, 3.14)
	anyArr = append(anyArr, []int{1, 2, 3})
	fmt.Println(anyArr...) // 这样的写法是展开

	classifier(anyArr...)
	// ===============================

	// ======== 接口赋值 ========
	b.Adder(1)
	res := b.Less(10)
	fmt.Println(res, a, b, &b)
	// ===============================

	// ======== 反射 reflect: TypeOf / ValueOf / Kind / 修改值 ========
	// 反射
	var some_int int32 = 32
	v := reflect.TypeOf(some_int)
	fmt.Println(v.Kind())

	// 一些reflect包相关的方法和使用
	var x float64 = 3.1415
	val := reflect.ValueOf(x)
	fmt.Println("type: ", reflect.TypeOf(x), val)
	fmt.Println("type: ", val.Type())
	fmt.Println("kind: ", val.Kind())
	fmt.Println("value: ", val.Float())
	fmt.Println("Interface: ", val.Interface())
	y := val.Interface().(float64)
	fmt.Println("val.Interface().(float64) ==>>>>", y)

	// CanSet, Elem, SetFloat
	the_val := reflect.ValueOf(x)
	// the_val.SetFloat(2.18)
	fmt.Println("CanSet: ", the_val.CanSet())
	the_addr_val := reflect.ValueOf(&x)
	fmt.Println("the_addr_val类型: ", the_addr_val.Type())
	fmt.Println("the_addr_val可否Set: ", the_addr_val.CanSet())
	the_elem_val := the_addr_val.Elem()
	fmt.Println("the_elem_val可否Set: ", the_elem_val.CanSet())
	the_elem_val.SetFloat(0.618)
	fmt.Println("查看新the_elem_val: ", the_elem_val)
	// ===============================

	// ======== 反射实战: 拆解接口里的结构体 ========
	// 再再再再懵逼一次
	/* mark 解释:
	- 这段是用反射"拆开"上面那个接口盒子, 看里面装了什么.
	- fmt.Println(secret) 会调用 String(), 所以打印 "I - Love - Golang" (像问一个人名字, 他自报家门).
	- reflect.ValueOf 是透视镜看值, TypeOf / value.Type() 是看类型(都是 main.NotKnownType), Kind() 是底层种类(struct).
	- NumField() = 字段个数 3, Field(i) = 第 i 个字段的值: "I", "Love", "Golang".
	- Method(0) = 导出方法里的第 1 个(按字母排序, 这里只有 String), Call(nil) = 无参调用它, 返回 [I - Love - Golang].
	*/
	fmt.Println(secret)
	value := reflect.ValueOf(secret)
	typee := reflect.TypeOf(secret)
	typee2 := value.Type()
	fmt.Println(typee, typee2)
	kindd := value.Kind()
	fmt.Println(kindd)
	fmt.Println(value.NumField())

	for i := 0; i < value.NumField(); i++ {
		fmt.Println(i, value.Field(i))
	}

	results := value.Method(0).Call(nil)
	fmt.Println(results)
	// ===============================

}
