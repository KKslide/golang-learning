package main

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

/*
主要学习基础数据类型.
golang数据类型包括: 基础类型、符合类型、引用类型、接口类型
*/

/* 常量, 变量
var num1, num2, num3 int = 11, 22, 33

func GetClass() (stuNum int, className, headTeacher string) {
	return 66, "class-1", "Mr.wang"
}

func main() {
	_hello_world_ := "hello world"
	num := 10
	fmt.Println(_hello_world_, num)

	// 变量: var
	var some_var string
	some_var = "this is a variable"
	fmt.Println(some_var)
	// var num1, num2, num3 int = 1, 2, 3
	fmt.Println(num1, num2, num3)

	// 常量
	const (
		num1 = 2
		num2 = 22
		num3 = 222
	)

	const AAA string = "AAA"

	// 丢掉不要的变量
	stuNum, _, _ := GetClass()
	fmt.Println(stuNum)

}
*/

func main() {

	chapter2 := "this is chapter - 2"
	fmt.Println(chapter2, reflect.TypeOf(chapter2))

	// const flag_a bool = false
	// var flag_b bool = true
	// flag_c := true

	// fmt.Println(flag_a, flag_b, flag_c)

	/*
		9种整型: 无符号4种, 有符号4种, uintptr
		有符号: int8, int16, int32, int64
		无符号: uint8, uint16, uint32, uint64
	*/

	// var num1 int16
	// var num2 int64
	// num1 = 11
	// num2 = 22
	// fmt.Println(num1 + num2)

	/*
		浮点型:
			float32 小数点后7位
			float64 小数点后15位
	*/
	// var val1 float64
	// val1 = 1
	// val2 := 2
	// val3 := 3.0
	// v := val1 + val3
	// fmt.Println(reflect.TypeOf(val2), reflect.TypeOf(val3))
	// fmt.Println(v)

	// var num1 float64
	// num1 = 1
	// num2 := 1.0000000000000001 // 15个0就可以
	// fmt.Println("相等吗", num1 == num2)

	/*
		字符串, 创建之后,无法修改这个字符串的内容, 长度固定... 特么的, 那以后怎么拼接啊?
	*/

	poem_a := "烹羊宰牛且为乐"
	poem_b := "会须一饮三百杯"
	fmt.Println(len(poem_a), "----", poem_a[2])
	fmt.Println(poem_b[0:])
	for i := 0; i < len(poem_a); i++ {
		// fmt.Println(poem_a[i]) // 这里是返回字节值
		fmt.Printf("%c", poem_a[i])
	}
	poem := poem_a + "," + poem_b
	fmt.Println(poem)

	for _, v := range poem {
		fmt.Printf("%c", v)
	}

	poem_byte := []byte(poem) // 字节切片
	fmt.Println("\n", poem_byte)
	poem_byte[7] = '|' // 这里要单引号才可以, 表示字符字面量（rune）,本质是一个整数（Unicode 码点）
	fmt.Printf("%s\n", poem)
	fmt.Printf("%s\n", poem_byte)

	poem_rune := []rune(poem)
	fmt.Println("poem_rune[7]", poem_rune[7])
	poem_rune[7] = '|'
	fmt.Println(string(poem_rune))

	// 打印后三个字符
	sentence := "会当凌绝顶,一览众山小"
	// s_rune := []rune(sentence)
	// last_three := string(s_rune[len(s_rune)-3:])
	// fmt.Println(last_three)

	res := print_last_three(sentence)
	fmt.Println(res)

	// strings包的应用
	some_str := "it is real easy to learn golang"
	fmt.Printf("这句英文 \"%s\" 是否以 \"%s\" 开头? \n", some_str, "it")
	fmt.Printf("%t\n", strings.HasPrefix(some_str, "it")) // 这里 %t 是什么意思?
	fmt.Printf("这句英文 \"%s\" 是否以 \"%s\" 结束? \n", some_str, "golang")
	fmt.Printf("%t\n", strings.HasSuffix(some_str, "golang"))
	fmt.Printf("这句英文 \"%s\" 里面是否包含 \"%s\"? \n", some_str, "easy")
	fmt.Printf("%t\n", strings.Contains(some_str, "easy"))

	en_str := "OneTwoThreeFourFiveSixSevenEightNineTen"
	cn_str := "一二三四五六七八九二二二"
	fmt.Println("看看行不行 ====> ", strings.ContainsAny(cn_str, "六"), strings.ContainsAny(en_str, "Six"))
	fmt.Println("strings.Index ====> ", strings.Index(cn_str, "三四"), strings.Index(en_str, "ThreeFour"))
	fmt.Printf("好像要用才可以: %v \n", strings.IndexRune(cn_str, '三'))
	fmt.Println("strings.LastIndex ====> ", strings.LastIndex(cn_str, "五六七"), strings.LastIndex(en_str, "FiveSixSeven"))

	// 字符替换
	other_cn_str := strings.Replace(cn_str, "二", "2", 1)
	fmt.Println("查看Replace ====> ", other_cn_str)
	replaced_cn_str := strings.ReplaceAll(cn_str, "二", "2")
	fmt.Println("查看ReplaceAll ====> ", replaced_cn_str)

	// 统计字符长度
	long_str := "123一tow三four五six七eight九ten"
	fmt.Println(len([]rune(long_str)))
	fmt.Println(utf8.RuneCountInString(long_str))

	// 大小写转换
	fmt.Println(strings.ToUpper(some_str))
	// strings.ToLower()

	// 修建
	strange_str := " !!! Golang !! ! "
	fmt.Printf("%v\n", strings.Trim(strange_str, "! "))
	fmt.Printf("%v\n", strings.Trim(strange_str, " ! "))

	fmt.Printf("%v\n", strings.TrimLeft(strange_str, "! "))
	fmt.Printf("%v\n", strings.TrimLeft(strange_str, " ! "))
	fmt.Printf("%v\n", strings.TrimLeft(strange_str, "!"))

	// 分割, 感觉和js/ts很像
	res1 := strings.Split("a,b,c,d,e,f,g", ",")
	fmt.Printf("%v %v %v\n", reflect.TypeOf(res1), res1, len(res1))
	fmt.Printf("%v\n", strings.Split("a face a war a army a man a hero", "a "))
	fmt.Printf("%v\n", strings.Split("abcdefg", ""))

	// 插入字符
	origin_str := "this is a splited line"
	splited_str := strings.Split(origin_str, " ")
	field_str := strings.Fields(origin_str)
	fmt.Printf("分割str:%v 切片化str: %v\n", splited_str, field_str)

	joined_str_1 := strings.Join(splited_str, " ")
	joined_str_2 := strings.Join(field_str, "_")
	fmt.Printf("第一种:%v\n第二种:%v\n", joined_str_1, joined_str_2)

	// strconv包
	// Itoa: 十进制数字转字符串
	fmt.Printf("%v %v\n", strconv.Itoa(123), reflect.TypeOf(strconv.Itoa(123)))
	// FormatFloat: 64浮点数转字符串
	temp_format_float := strconv.FormatFloat(3.1415926, 'g', -1, 64)
	fmt.Printf("%v %v\n", temp_format_float, reflect.TypeOf(temp_format_float))
	// Atoi: 字符串转十进制数
	// ParseFloat: 字符串转64浮点数

	some_var := 99
	fmt.Printf("内存地址: %v, 值: %v\n", &some_str, some_var)
	some_var_pointer := &some_var
	*some_var_pointer += 1
	fmt.Printf("查看变化值: %v", some_var)

}

func print_last_three(sentence string) string {
	s_rune := []rune(sentence)
	last_three := string(s_rune[len(s_rune)-3:])
	return last_three
}
