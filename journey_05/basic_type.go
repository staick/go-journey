package main

import "fmt"

func main() {
	var age = 12
	fmt.Printf("%T\n", age)

	var age2 uint8 = 28
	fmt.Printf("%T\n", age2)

	var a byte = 'a'
	fmt.Printf("%c %d\n", a, a)

	var b byte = 97
	fmt.Printf("%c %d\n", b, b)

	var c uint8 = 97
	fmt.Printf("%c %d\n", c, c)

	var z rune = '中'
	fmt.Printf("%c %d\n", z, z)

	fmt.Println("Staick\tHello")
	fmt.Println("'Staick'Hello")
	fmt.Println("\"Staick\"Hello")
	fmt.Println("\\Staick\\Hello")
	fmt.Println("Staick\nHello")
	// 多行打印
	fmt.Println(`hello ls
	world
	`)

	// 零值/默认值
	var f int
	var g bool
	var h string
	fmt.Printf("%#v %#v %#v\n", f, g, h)

}
