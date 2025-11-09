package main

import "fmt"

type Student struct {
    Name    string
    Roll    string
    Marks   [5]int
    Total   int
    Average float64
    Grade   string
}

func (s *Student) Calculate() {
    s.Total = 0
    for _, mark := range s.Marks {
        s.Total += mark
    }
    s.Average = float64(s.Total) / 5.0
    
    if s.Average >= 90 {
        s.Grade = "A"
    } else if s.Average >= 80 {
        s.Grade = "B"
    } else if s.Average >= 70 {
        s.Grade = "C"
    } else if s.Average >= 60 {
        s.Grade = "D"
    } else {
        s.Grade = "F"
    }
}

func (s *Student) Display() {
    fmt.Println("\n========== RESULT ==========")
    fmt.Printf("Name    : %s\n", s.Name)
    fmt.Printf("Roll No : %s\n", s.Roll)
    fmt.Printf("Marks   : %v\n", s.Marks)
    fmt.Printf("Total   : %d\n", s.Total)
    fmt.Printf("Average : %.2f\n", s.Average)
    fmt.Printf("Grade   : %s\n", s.Grade)
    fmt.Println("============================")
}