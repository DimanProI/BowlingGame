package main

import "fmt"

func Score(rolls []int) int {
    total := 0
    index := 0
    for frame := 0; frame < 10; frame++ {
        if rolls[index] == 10 {
            total += 10 + rolls[index+1] + rolls[index+2]
            index++
        } else {
            roll1 := rolls[index]
            roll2 := rolls[index+1]
            if roll1 + roll2 == 10 { 
                total += 10 + rolls[index+2]
            } else {
                total += roll1 + roll2
            }
            index += 2
        }
    }
    return total
}

func main() {
	//Примеры: 1. Только страйки 2. Просто пример со spare (не знаю как на русском не играл в боулинг) 3. Только нули
    allStrikes := make([]int, 12)
    for i := range allStrikes {
        allStrikes[i] = 10
    }
    fmt.Printf("Score: %d\n", Score(allStrikes))

    example := []int{5, 5, 9, 0, 9, 0, 9, 0, 9, 0, 9, 0, 9, 0, 9, 0, 9, 0, 9, 0}
    fmt.Printf("Score: %d\n", Score(example)) 

    zeros := make([]int, 20)
    fmt.Printf("All zeros score: %d\n", Score(zeros))
}