package manual

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func init2() {
	buf := &bytes.Buffer{}
	person := struct {
		Name string
		Age  int
	}{"Alan", 20}

	//os.File
	//json.NewEncoder(os.Stdout).Encode(person)
	json.NewEncoder(buf).Encode(person)
	buf.Reset()
	var b byte = 'A'
	b = '\n'
	buf.WriteByte(b)
	buf.WriteByte('A')
	fmt.Println(buf.String())
}
