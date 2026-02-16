package main

import (
	"fmt"
	"time"
)

type Queue struct {
	Id   int
	Name string
	Wait int
}

func main() {
	queue := []Queue{
		{Id: 1, Name: "jule", Wait: 5},
		{Id: 2, Name: "ayu", Wait: 2},
		{Id: 3, Name: "winda", Wait: 2},
	}

	fmt.Println("Pemesanan Seblak Teteh")

	ch := make(chan Queue)

	go func() {
		for x := 0; x < len(queue); x++ {
			ch <- queue[x]
		}
		close(ch)
	}()

	start := time.Now()

	for item := range ch {
		fmt.Println("Menunggu antrian...")

		time.Sleep(time.Duration(item.Wait) * time.Second)

		fmt.Printf("Pesanan: %s selesai dalam %d detik\n", item.Name, item.Wait)
	}

	duration := time.Since(start)
	fmt.Printf("\nSemua pesanan selesai dalam %.0f detik\n", duration.Seconds())
}
