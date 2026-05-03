package manual

import (
	"fmt"
	"os"
	"runtime/trace"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 3; i++ {
		fmt.Printf("Worker %d is working: step %d\n", id, i)
		time.Sleep(time.Millisecond * 100) // имитация работы
	}
}

func main11() {
	// Создаем файл для трассировки
	f, err := os.Create("trace.out")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// Стартуем трассировку
	if err := trace.Start(f); err != nil {
		panic(err)
	}
	defer trace.Stop()

	go func() {
		fmt.Println("zombie")
		select {}
	}()

	// Создаем несколько горутин
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	wg.Wait()
	fmt.Println("All workers done")
	//go tool trace trace.out
}
