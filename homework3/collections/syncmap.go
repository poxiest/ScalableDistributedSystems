package main

import (
	"fmt"
	"sync"
	"time"
)

func syncmap() {
	var m sync.Map
	var wg sync.WaitGroup

	start := time.Now()

	for g := 0; g < 50; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				key := g*1000 + i
				m.Store(key, i)
			}
		}(g)
	}

	wg.Wait()
	elapsed := time.Since(start)

	var length int
	m.Range(func(key, value interface{}) bool {
		length++
		return true
	})

	fmt.Println("SyncMap: Length of map:", length)
	fmt.Println("SyncMap: Total time taken:", elapsed)
}
