package main

import "fmt"

func main() {
	var age int
	fmt.Print("请输入你的年龄：")
	fmt.Scan(&age)
	if age <= 0 {
		fmt.Println("未出生")
	} else if age < 18 {
		fmt.Println("未成年")
	} else {
		fmt.Println("成年")
	}
}
