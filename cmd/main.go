
package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"

    "github.com/Anujmishra2005/go-smart-calculator/internal/calculator"
)

func main() {
    reader := bufio.NewReader(os.Stdin)

    fmt.Println("================================")
    fmt.Println("       GO SMART CALCULATOR")
    fmt.Println("================================")

    for {
        fmt.Print("\nEnter first number: ")
        a, err := readNumber(reader)
        if err != nil {
            fmt.Println("Invalid number!")
            continue
        }

        fmt.Print("Enter operator (+, -, *, /, %): ")
        op, _ := reader.ReadString('\n')
        op = strings.TrimSpace(op)

        fmt.Print("Enter second number: ")
        b, err := readNumber(reader)
        if err != nil {
            fmt.Println("Invalid number!")
            continue
        }

        result, err := calculator.Calculate(a, b, op)

        if err != nil {
            fmt.Println("Error:", err)
        } else {
            fmt.Printf("Result: %v\n", result)
        }

        fmt.Print("\nContinue? (y/n): ")
        choice, _ := reader.ReadString('\n')

        if strings.ToLower(strings.TrimSpace(choice)) != "y" {
            break
        }
    }

    fmt.Println("\nThank you for using Go Smart Calculator!")
}

func readNumber(reader *bufio.Reader) (float64, error) {
    input, err := reader.ReadString('\n')
    if err != nil {
        return 0, err
    }

    return strconv.ParseFloat(strings.TrimSpace(input), 64)
}
