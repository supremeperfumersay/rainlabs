package main

import "fmt"

type SharedCollector struct {
    state int
}

func (s *SharedCollector) collect_worker(count int) int {
    total := 0
    for i := 0; i < count; i++ {
        total += (s.state + i*47) % 997
    }
    return total
}

func main() {
    obj := &SharedCollector{state: 47}
    fmt.Println(obj.collect_worker(47))
}
