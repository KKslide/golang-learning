package main

import (
	"fmt"
	"reflect"
	"slices"
)

/** =======part-1 数组========= **/
// 又是数组, golang的数组和js/ts的很不一样
// 一定要有长度, 而且数据类型要一致, 而且不用Array关键字
/** ====================== **/

func main() {
	fmt.Println("04 - Composite Data Type")

	/** =======part-1 数组========= **/
	var arr_demo_len5 = [5]int{1, 2, 3, 4, 5}
	var arr_demo [5]int // 什么都不做, 初始值为0
	arr_demo_3 := [3]string{"1", "2", "3"}
	fmt.Println(arr_demo_len5, arr_demo, arr_demo_3)
	fmt.Println(arr_demo_len5[0], arr_demo[1], arr_demo_3[2])
	// 遍历
	for i, v := range arr_demo_len5 {
		fmt.Printf("索引%v:, 值:%v \n", i, v)
	}

	// 修改元素..忽略...

	// 指针数组...这个使用场景多吗? 后面再看看
	pointer_arr_len3 := [3]*int{0: new(int), 1: new((int))}
	fmt.Println(pointer_arr_len3)
	*pointer_arr_len3[0] = 10
	*pointer_arr_len3[1] = 20
	fmt.Println(pointer_arr_len3)

	// 多维数组| 这个和以前写法不同... 这个应该用得也不多吧- -
	dimension_arr := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(dimension_arr)

	/** ====================== **/

	/** =======part-2 切片========= **/
	// Slice, 应该是这么叫吧- -
	// 而这个数据结构更像js/ts的array了
	slice_demo := make([]int, 5)
	slice_demo2 := make([]int, 3, 5)
	slice_demo3 := make([]int, 0, 5)
	fmt.Println("看看slice_demo: ", slice_demo)
	fmt.Println("看看slice_demo2: ", slice_demo2)
	fmt.Println("看看slice_demo3: ", slice_demo3)

	slice_literal := []string{"red", "green", "blue"}
	slice_literal2 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println("查看字面量切片: ", slice_literal)
	fmt.Println("查看字面量切片: ", slice_literal2)

	fmt.Printf("查看两者差异:%v, %v\n", reflect.TypeOf(arr_demo), reflect.TypeOf(slice_demo))

	// 切片和数组的赋值方式, 和其他语言差别不大, 暂时忽略..
	// 分割方式也很简单
	fmt.Println(slice_literal2[2:5], len(slice_literal2[2:5]))
	fmt.Println("????", slice_literal2[2:7:8], len(slice_literal2[2:7:8]))
	new_slice := slice_literal2[2:5]
	new_slice[0] = 999
	fmt.Println("查看切片: ", slice_literal2)

	// 克隆切片, 就不会有改了一个就会动到另外一个的影响了
	// 方式1
	clone_slice := slices.Clone(slice_literal)
	// 方式2.. 好特么长
	clone_slice2 := make([]string, len(slice_literal))
	copy(clone_slice2, slice_literal)

	// clone_slice[3] = "yellow" // 特么的还不能像js/ts一样写
	clone_slice[2] = "yellow"
	fmt.Println(slice_literal, clone_slice, clone_slice2)

	// 切片的 添加/删除/裁剪...操作, 用标准库 "slices" 就好了

	/** ====================== **/

	/** =======part-2 映射========= **/
	// Map 这个就和js/ts 的Object很相似了
	// 创建
	// 方法1 - make
	obj_demo := make(map[string]int)
	fmt.Println(obj_demo)

	// 方法2 - 直接写
	obj_demo2 := map[string]string{"name": "lyk", "age": "28", "hobby": "women"}
	fmt.Println(obj_demo2)

	// 改起来, 像过去, 需要哪里点哪里, 现在需要[]这么写了
	obj_demo["A"] = 2

	/*
		var aaa map[string]string
		上面这样写是不可以的, 要像下面这样就可以了
		aaa := map[string]string{}
		aaa["a"] = "a"
		fmt.Println(aaa)
	*/

	// 遍历
	for key, val := range obj_demo2 {
		fmt.Printf("键值对: %v ===>>> %v\n", key, val)
	}

	// 删除元素 delete
	delete(obj_demo2, "hobby")
	fmt.Println(obj_demo2)

	/** ====================== **/
}
