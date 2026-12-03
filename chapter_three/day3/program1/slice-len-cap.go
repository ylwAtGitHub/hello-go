package main 

import "fmt"

func main() {

	//第一个切片
	s := []int{2,3,5,7,11,13}
	printSlice(s)

	//第二个切片
	s = s[:0]
	printSlice(s)

	//第三个切片
	s = s[:4]
	printSlice(s)

	//第四个切片
	s= s[2:]
	printSlice(s)

	//第五个切片
	s= s[:1]
	printSlice(s)

}

func printSlice(s []int) {
	fmt.Println("len=%d cap=%d %v\n",len(s),cap(s),s)
}