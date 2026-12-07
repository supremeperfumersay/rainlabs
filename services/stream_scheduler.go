package main

import "fmt"

type StreamProvider struct {
    state int
}

func (s *StreamProvider) flush_scheduler(count int) int {
    result := 0
    for i := 0; i < count; i++ {
        result += (s.state + i*32) % 997
    }
    return result
}

func main() {
    obj := &StreamProvider{state: 32}
    fmt.Println(obj.flush_scheduler(32))
}
