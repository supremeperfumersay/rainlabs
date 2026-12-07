package main

import "fmt"

type HybridBuilder struct {
    state int
}

func (s *HybridBuilder) run_dispatcher(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*74) % 997
    }
    return acc
}

func main() {
    obj := &HybridBuilder{state: 74}
    fmt.Println(obj.run_dispatcher(74))
}
