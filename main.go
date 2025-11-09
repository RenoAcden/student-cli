package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

func main() {
    reader := bufio.NewReader(os.Stdin)
    
    fmt.Print("Enter Name: ")
    name, _ := reader.ReadString('\n')
    name = strings.TrimSpace(name)
    
    fmt.Print("Enter Roll No: ")
    roll, _ := reader.ReadString('\n')
    roll = strings.TrimSpace(roll)
    
    var marks [5]int
    subjects := []string{"Math", "Physics", "Chemistry", "English", "CS"}
    
    for i := 0; i < 5; i++ {
        fmt.Printf("Enter %s marks: ", subjects[i])
        input, _ := reader.ReadString('\n')
        input = strings.TrimSpace(input)
        marks[i], _ = strconv.Atoi(input)
    }
    
    student := Student{
        Name:  name,
        Roll:  roll,
        Marks: marks,
    }
    
    student.Calculate()
    student.Display()
}