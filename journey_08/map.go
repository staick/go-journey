package main

import "fmt"

func main() {
	var userMap map[int]string = map[int]string{
		1: "张三",
		2: "李四",
		3: "王五",
	}
	fmt.Println(userMap)
	fmt.Println(userMap[1])
	fmt.Println(userMap[4]) // 找不到会返回默认值
	value, ok := userMap[5] // 用两个值来接收，如果查不到ok=false
	fmt.Println(value, ok)

	// 修改和设置
	userMap[1] = "Staick"
	fmt.Println(userMap)

	// 删除
	delete(userMap, 3)
	fmt.Println(userMap)

	// map创建的时候要赋值，不复制默认是nil，后续无法添加元素
}
