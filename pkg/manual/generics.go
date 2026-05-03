package manual

import "fmt"

//type Number int

/*func (n *Number) Inc() int {
	return int(*n) + 1
}*/

/*
var a int = 1
var b int = 1
Max(Number(a), Number(b))*/

/*
var a int = 1
var b int = 1
Max(a, b)
*/

type EmptyStruct struct {
}
type Number interface {
	int | int32 | int64 | float32 | float64 //| EmptyStruct нельзя тут
}

func Max[T Number](a T, b T) T {
	if a > b {
		return a
	}
	return b
}
func init6() {
	fmt.Println(Max(1, 2.5))
}
