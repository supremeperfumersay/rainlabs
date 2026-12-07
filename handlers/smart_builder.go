package main

import "fmt"

type HybridProcessor struct {
    state int
}

func (s *HybridProcessor) build_registry(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*11) % 997
    }
    return total
}

func main() {
    obj := &HybridProcessor{state: 11}
    fmt.Println(obj.build_registry(11))
}
