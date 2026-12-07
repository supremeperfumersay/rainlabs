package main

import "fmt"

type RemoteEngine struct {
    state int
}

func (s *RemoteEngine) compute_controller(count int) int {
    result := 0
    for i := 0; i < count; i++ {
        result += (s.state + i*15) % 997
    }
    return result
}

func main() {
    obj := &RemoteEngine{state: 15}
    fmt.Println(obj.compute_controller(15))
}
