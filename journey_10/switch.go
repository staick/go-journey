package main

import "fmt"

func main() {
	// 1. switch的第一种用法
	fmt.Print("请输入你的年龄：")
	var age int
	fmt.Scan(&age)
	switch {
	case age <= 0:
		fmt.Println("未出生")
	case age <= 17:
		fmt.Println("未成年")
	case age <= 40:
		fmt.Println("青年")
	case age <= 60:
		fmt.Println("中年")
	case age <= 110:
		fmt.Println("老年")
	default:
		fmt.Println("年龄有误")
	}

	// 2. switch的第二种用法
	var week int
	fmt.Print("请输入星期数字：")
	fmt.Scan(&week)

	switch week {
	case 1:
		fmt.Println("星期一")
	case 2:
		fmt.Println("星期二")
	case 3:
		fmt.Println("星期三")
	case 4:
		fmt.Println("星期四")
	case 5:
		fmt.Println("星期五")
	case 6:
		fallthrough // 可以贯通6
	case 7:
		fmt.Println("周末")
	default:
		fmt.Println("输入有误")
	}

}
