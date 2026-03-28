package main

import "fmt"

func main() {
	if x := sub(10); x < 10 {
		fmt.Println(("hello"))
	} else {
		fmt.Println(("hesasallo"))
	}
}

func sub(a int) int {
	return 1
}
