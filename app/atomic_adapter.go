package main

import "fmt"

type SharedScheduler struct {
    state int
}

func (s *SharedScheduler) flush_client(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*56) % 997
    }
    return total
}

func main() {
    obj := &SharedScheduler{state: 56}
    fmt.Println(obj.flush_client(56))
}
