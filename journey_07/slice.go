package main

import (
	"fmt"
	"sort"
)

func main() {
	// 声明切片
	var nameList []string
	fmt.Println(nameList == nil)  // true
	nameList = append(nameList, "张三")
	nameList = append(nameList, "李四")
	fmt.Println(nameList)

	// 声明并赋值
	var nameListOne = []string{}
	fmt.Println(nameListOne == nil)  // false
	nameListTwo := []string{}
	nameListTwo = make([]string, 0)
	fmt.Println(nameListTwo)

	// 创建全是0的切片
	ageList := make([]int ,3)
	fmt.Println(ageList)

	// 数组切片
	array := [3]int{1, 2, 3}
	slices := array[:]
	fmt.Println(slices)
	fmt.Println(array[0:])
	fmt.Println(array[0:1])
	fmt.Println(array[0:2])

	// 切片排序
	var ints = []int{4, 8, 3, 2}
	sort.Ints(ints)  // 升序
	fmt.Println(ints)

	sort.Sort(sort.Reverse(sort.IntSlice(ints)))  // 降序
	fmt.Println(ints)
}