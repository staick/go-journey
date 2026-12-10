package main

import "fmt"

func main() {
	// 数组定义
	var nameList [3]string = [3]string{"张三", "李四", "王五"}
	fmt.Println(nameList)

	// 数组索引，go 不支持负向索引
	fmt.Println(nameList[0])
	fmt.Println(nameList[1])
	fmt.Println(nameList[2])

	// 数组长度
	fmt.Println(len(nameList))
	fmt.Println(nameList[len(nameList) - 1]) // 由于没有负向索引，可以这样来实现

	// 改变数组元素
	nameList[0] = "赵六"
	fmt.Println(nameList)
}