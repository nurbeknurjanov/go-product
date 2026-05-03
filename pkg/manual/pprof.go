package manual

import _ "net/http/pprof"
import "net/http"

type SomeA struct {
	Name string
}

func Some() struct{ Name string } {
	a := SomeA{"Asdf"}
	return a
}

func main2() {
	go func() {
		http.ListenAndServe("localhost:6060", nil) //http://localhost:6060/debug/pprof/
	}()

	a := Some()
	_ = a

	select {} // блок навсегда

}

/*
http://localhost:6060/debug/pprof/profile?seconds=30
Здесь seconds=30 — сколько секунд собирать профиль CPU.

go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
go tool pprof http://localhost:6060/debug/pprof/heap

*/
