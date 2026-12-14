package main

import (
	"fmt"
	"reflect"
	"strings"
)

/*
感觉和js/ts的object很相似
*/

func main() {
	fmt.Println("06 - Struct")

	type struct_demo struct {
		name  string
		age   int32
		hobby string
	}

	var sd *struct_demo
	sd = new(struct_demo)

	fmt.Println(sd) // &{ 0 }

	sd.name = "lykang"
	sd.age = 28
	sd.hobby = "women"

	fmt.Println(sd) // &{lykang 28 women}

	type someStruct struct{ x int }
	var obj_x someStruct
	var obj_y *someStruct
	fmt.Println(obj_x, obj_x.x)
	fmt.Println(obj_y, new(someStruct))

	// 字面量语法实现一个结构体
	some_guy := &struct_demo{"lykang", 30, "coding"} // 混合字面量语法
	a_guy := struct_demo{"刘亦菲", 26, "dancing"}
	fmt.Println(*some_guy, some_guy, a_guy)

	type Sleep struct {
		strart int
		end    int
	}

	// AAA := Sleep{1,2}
	AAA := Sleep{end: 6, strart: 2}
	// AAA := Sleep{end: 10}
	fmt.Println("AAA:", AAA) // 上面三种方式都可以实现一个结构体

	// ================
	type Person struct {
		firstName string
		lastName  string
	}

	callName := func(p *Person) {
		p.firstName = strings.ToUpper(p.firstName)
		p.lastName = strings.ToUpper(p.lastName)
	}

	// ————值类型—————
	var P1 Person
	P1.firstName = "brad"
	P1.lastName = "pitt"
	callName(&P1)
	fmt.Println(P1.firstName, P1.lastName)

	// ————指针—————
	P2 := new(Person)
	P2.firstName = "peter"
	P2.lastName = "parker!!"
	(*P2).lastName = "parker" // 这样也可以
	callName(P2)
	fmt.Println(P2.firstName, P2.lastName)

	// ————字面量—————
	P3 := &Person{"mother", "fucker"}
	callName(P3)
	fmt.Println(P3.firstName, P3.lastName)

	// =======用struct来实现链表数据结构=======
	type Node struct {
		data float64
		su   *Node
	}

	// =======双向链表========
	type LinkedNode struct {
		pre  *LinkedNode
		data float64
		su   *LinkedNode
	}

	// =======二叉树=========
	type Tree struct {
		left  *Tree
		data  float64
		right *Tree
	}

	// =======结构体转换=========
	/* 定义一个float_num, 再定义一个别名 */
	type float_num struct {
		f float64
	}

	type fn float_num // 原来是这样子定义别名

	num1 := float_num{3.14}
	num2 := fn{3.14}
	fmt.Println(num1.f, num2.f, num1, num2)
	var num3 = fn(num2)
	fmt.Println(num3.f, num3)

	/*
		把结构体当作参数传给函数的方式有两种
		1、形式参数: 直接传
		2、指针参数: 传指针(使用&取址符)
	*/
	type Employee struct {
		ID      int
		Name    string
		Address string
		Phone   string
	}

	/*
		结构体当作函数的参数传递, 有两种方式:
			形式参数, 指针参数
				行参形式,在函数里会变成实际参数, 也就是副本
				如果有对它进行操作的话, 不会影响到原本的值
				指针参数,就不同,会被影响到的
	*/

	// 字面量
	the_chosen_one := &Employee{1, "lykang", "guangzhou", "13143352449"}

	// 值类型
	var the_chosen_two Employee
	the_chosen_two.ID = 2
	the_chosen_two.Name = "Jason"
	the_chosen_two.Address = "Leonida"
	the_chosen_two.Phone = "123456"

	// 指针型
	the_chosen_three := new(Employee)
	the_chosen_three.ID = 3
	the_chosen_three.Name = "Lucia"
	the_chosen_three.Address = "Liberty city"
	the_chosen_three.Phone = "78910"

	callByFormalParam := func(employee Employee) {
		employee.Name += " formal parameter"
	}

	callByPointerParam := func(employee *Employee) {
		employee.Name += " pointer parameter"
	}

	callByFormalParam(*the_chosen_one)
	callByPointerParam(the_chosen_one)

	callByFormalParam(the_chosen_two)
	callByPointerParam(&the_chosen_two)

	callByFormalParam(*the_chosen_three)
	callByPointerParam(the_chosen_three)

	fmt.Println(the_chosen_one)
	fmt.Println(the_chosen_two)
	fmt.Println(the_chosen_three)

	// 大概记得就好了, 这个是用解引符* 获取指针的实际值
	typeOfOne := reflect.TypeOf(*the_chosen_one)
	fmt.Println(typeOfOne.Field(0))

	// Struct Tags (标签结构体) 使用频率极高
	type TagType struct {
		field1 bool   `info:"标签1"` // 一定要这样写!!
		field2 string `info:"标签2"`
		field3 int    `info:"标签3"`
	}

	refTag := func(tt TagType, ix int) {
		ttType := reflect.TypeOf(tt)
		ixField := ttType.Field(ix)
		descField := ixField.Tag.Get("info")
		// 打印标签
		fmt.Printf("%v --- %v\n", ixField.Tag, descField)
	}

	a_taged_struct := TagType{true, "爱我多久?", 10000}
	for i := 0; i < 3; i++ {
		refTag(a_taged_struct, i)
	}

}
