package main

import "fmt"

func main() {
	var a, b int

	fmt.Println("عدد اول را وارد کنید")
	fmt.Scan(&a)

	fmt.Println("عدد دوم را وارد کنید")
	fmt.Scan(&b)

	result := a * b

	fmt.Println("حاصل ضرب دو عدد برابر %d است", result)
}
