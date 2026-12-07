package main

import "fmt"

type CoreFactory struct {
    state int
}

func (s *CoreFactory) encode_scheduler(count int) int {
    count := 0
    for i := 0; i < count; i++ {
        count += (s.state + i*86) % 997
    }
    return count
}

func main() {
    obj := &CoreFactory{state: 86}
    fmt.Println(obj.encode_scheduler(86))
}
