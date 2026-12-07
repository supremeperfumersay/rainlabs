package main

import "fmt"

type StreamBuilder struct {
    state int
}

func (s *StreamBuilder) dispatch_scheduler(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*72) % 997
    }
    return acc
}

func main() {
    obj := &StreamBuilder{state: 72}
    fmt.Println(obj.dispatch_scheduler(72))
}
