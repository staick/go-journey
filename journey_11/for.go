package main

import "fmt"

func main() {
	// 1. for的第一种用法，和其他语言中的for类似
	var sum int
	for i := 1; i <= 100; i++ {
		sum += i
	}
	fmt.Println(sum)

	// 2. for相当于其它语言中的while
	count := 10
	for {
		fmt.Println(count)
		count -= 1
		if count <= 0 {
			break
		}
	}

	// 3. for循环遍历切片
	var list = []string{"张三", "李四", "王五"}
	for index, value := range list {
		fmt.Println(index, value)
	}

	// 4. for循环遍历map
	var dict map[int]string = map[int]string{
		1: "张三",
		2: "李四",
		3: "王五",
	}
	for key, value := range dict {
		fmt.Println(key, value)
	}
}
