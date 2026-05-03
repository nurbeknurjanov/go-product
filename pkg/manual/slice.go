package manual

import (
	"fmt"
)

func read(s []string) {
	s = append(s, "H")
	s = append(s, "e", "llo")
}
func init1() {
	s := make([]string, 10)
	read(s[:0])
	fmt.Println(s)
}
