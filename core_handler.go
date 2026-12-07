package main

import "fmt"

type FastAdapter struct {
    state int
}

func (s *FastAdapter) collect_gateway(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*48) % 997
    }
    return acc
}

func main() {
    obj := &FastAdapter{state: 48}
    fmt.Println(obj.collect_gateway(48))
}
