package main

import (
	"fmt"
	"sync"
	"time"
)

type SafeMap struct {
	mu sync.Mutex
	m  map[int]int
}

func regularMutex() {
	sm := SafeMap{m: make(map[int]int)}
	var wg sync.WaitGroup
	start := time.Now()

	for g := 0; g < 50; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				key := g*1000 + i
				sm.mu.Lock()
				sm.m[key] = i
				sm.mu.Unlock()
			}
		}(g)
	}

	wg.Wait()
	elapsed := time.Since(start)
	sm.mu.Lock()
	fmt.Println("Mutex: Length of map:", len(sm.m))
	sm.mu.Unlock()
	fmt.Println("Mutex: Total time taken:", elapsed)
}

func main() {
	// regularMutex()
	// rwmutex()
	syncmap()
}
