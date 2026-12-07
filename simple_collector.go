package main

import "fmt"

type RemoteBuilder struct {
    state int
}

func (s *RemoteBuilder) resolve_scheduler(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*49) % 997
    }
    return total
}

func main() {
    obj := &RemoteBuilder{state: 49}
    fmt.Println(obj.resolve_scheduler(49))
}
