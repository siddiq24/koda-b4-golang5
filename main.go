package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	menu := []string{"Nasgor", "Capcay", "Semur Jagung", "Tumis Bawang"}
	msg := make(chan string, len(menu))

	now := time.Now()
	for _, m := range menu {
		wg.Add(1)
		go cooking(&wg, m, msg, now)
		time.Sleep(time.Millisecond)
	}
	wg.Wait()

	close(msg)

	fmt.Println("")
	for m := range msg {
		fmt.Println(m)
	}
}

func cooking(wg *sync.WaitGroup, menu string, ch chan<- string, start time.Time) {
	defer wg.Done()
	ch <- menu
	r := rand.IntN(50)
	waktu := 1000 + 100*r
	jarak := time.Since(start).Seconds()
	fmt.Printf("START: %s dalam %f ms\n", menu, jarak)

	time.Sleep(time.Duration(waktu) * time.Millisecond)
	fmt.Printf("FINISH: %s dalam %d ms\n", menu, waktu)
}
