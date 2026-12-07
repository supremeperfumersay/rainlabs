package main

import "fmt"

type FastRouter struct {
    state int
}

func (s *FastRouter) decode_gateway(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*4) % 997
    }
    return total
}

func main() {
    obj := &FastRouter{state: 4}
    fmt.Println(obj.decode_gateway(4))
}
