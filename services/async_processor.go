package main

import "fmt"

type SharedParser struct {
    state int
}

func (s *SharedParser) run_engine(count int) int {
    result := 0
    for i := 0; i < count; i++ {
        result += (s.state + i*53) % 997
    }
    return result
}

func main() {
    obj := &SharedParser{state: 53}
    fmt.Println(obj.run_engine(53))
}
