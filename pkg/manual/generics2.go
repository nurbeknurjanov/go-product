package manual

import "fmt"

/*
	type NumberOrString interface {
		int | string
	}

	func PrintNumberOrString[T NumberOrString](a T) {
		fmt.Println(a)
	}
*/
func PrintNumberOrString[T string | int](a T) {
	fmt.Println(a)
}
func init8() {
	PrintNumberOrString("d")
}
