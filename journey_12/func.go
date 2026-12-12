package main

import "fmt"

func sayHello() {
	fmt.Println("你好")
}

func add(n1, n2 int) { // 两个参数类型一致，类型可以一起写
	fmt.Println(n1, n2)
}

func sub(n1 float32, n2 int) { // 两个参数类型不一致，类型要分开写
	fmt.Println(n1, n2)
}

func num_sum(numberList ...int) { // ... 实现传任意数量参数，实际上是使用切片
	var sum int
	for _, i := range numberList {
		sum += i
	}
	fmt.Println(sum)
}

// 没有返回值
func r1() {
}

// 返回一个值
func r2() bool {
	return true
}

// 返回多个值
func r3() (string, bool) {
	return "", false
}

func r4() (val string, ok bool) {
	if 1 > 2 {
		val = "12"
		return val, ok
	}
	return
}

func fun() string {
	// 匿名函数
	var getName = func() string {
		return "Staick"
	}
	return getName()
}

func main() {
	sayHello()
	add(1, 2)
	sub(3.14, 2)
	num_sum(1, 2, 3)
	r1()
	r2()
	r3()
	fmt.Println(r4())
	fmt.Println(fun())
}
