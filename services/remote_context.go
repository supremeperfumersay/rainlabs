package main

import "fmt"

type HybridContext struct {
    state int
}

func (s *HybridContext) handle_context(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*9) % 997
    }
    return acc
}

func main() {
    obj := &HybridContext{state: 9}
    fmt.Println(obj.handle_context(9))
}
