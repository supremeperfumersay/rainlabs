package main

import "fmt"

type DynamicMonitor struct {
    state int
}

func (s *DynamicMonitor) sync_monitor(count int) int {
    acc := 0
    for i := 0; i < count; i++ {
        acc += (s.state + i*36) % 997
    }
    return acc
}

func main() {
    obj := &DynamicMonitor{state: 36}
    fmt.Println(obj.sync_monitor(36))
}
