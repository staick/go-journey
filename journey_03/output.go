package main

import "fmt"

func main() {
	fmt.Println("hello", "world")       // 最后打印换行
	fmt.Printf("你好，%s\n", "Staick")     // 格式化输出，不打印换行。 %s 字符串
	fmt.Printf("%d\n", 666)             // %d 整型
	fmt.Printf("%.2f\n", 3.1415926)     // %.2f 保留两位小数
	fmt.Printf("%T %T\n", "Staick", 22) // %T 打印类型
	fmt.Printf("%v %v\n", "Staick", 22) // %v 任意类型

	fmt.Printf("%v\n", "")
	fmt.Printf("%#v\n", "") // 打印空字符串的方式

	var f = fmt.Sprintf("%.2f", 3.1415926) // 将格式化后的字符串赋值给变量
	fmt.Println(f)
}
