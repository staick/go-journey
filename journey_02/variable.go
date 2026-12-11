package main

import (
	"fmt"

	"github.com/staick/go-journey/journey_02/version"
)

// 全局变量只能使用var关键字定义
var weight = 70

// weight := 70  不能使用短声明

func main() {
	// 声明
	var name string
	// 赋值
	name = "Staick"
	fmt.Println(name)

	// 声明并赋值
	var age int = 28
	fmt.Println(age)

	// 省略类型
	var gender = "male"
	fmt.Println(gender)

	// 声明并赋值 短声明符号
	height := 165
	fmt.Println(height)

	fmt.Println(weight)

	// 多个变量定义
	var a, b = 1, 2
	fmt.Println(a, b)

	// 多个变量定义的另外一种形式
	var (
		c = 3
		d = 4
	)
	fmt.Println(c, d)

	// 常量，需要声明并赋值. 赋值之后不能修改
	const VERSION string = "1.0.0"

	// 跨包访问的变量，首字母要大写
	fmt.Println(version.Version)
	// fmt.Println(version.name) 首字母非大写，无法访问

}
