
# Go Smart Calculator

A command-line calculator built using Go, demonstrating fundamental Go programming concepts, modular architecture, error handling, and unit testing.

## Features

- Addition, subtraction, multiplication and division
- Modulo operation
- Input validation
- Division-by-zero handling
- Interactive command-line interface
- Modular package structure
- Unit testing

## Technologies Used

- Go
- Go Standard Library
- Go Testing Package

---

## Project Structure

```text
go-smart-calculator/
│
├── cmd/
│   └── main.go
│
├── internal/
│   └── calculator/
│       ├── calculator.go
│       └── calculator_test.go
│
├── go.mod
└── README.md
```

### File Responsibilities

#### 1. `go.mod`

This file defines the Go module for the project.

It contains:
- Module path used to identify the project.
- Go language version.
- External dependency requirements, if any.

It allows Go to understand the project as a module and manage its packages and dependencies.

#### 2. `cmd/main.go`

This is the application's entry point.

It contains the `main()` function, which starts the calculator application.

Responsibilities:

- Displays the calculator interface.
- Accepts user input through the command line.
- Reads numbers and operators.
- Validates numeric input.
- Calls the calculator package to perform operations.
- Displays the result or error.
- Allows users to perform multiple calculations until they exit.

The `bufio` package is used to read input, while `strconv` converts string input into floating-point numbers.

The main application does not implement mathematical operations itself. Instead, it delegates that responsibility to the calculator package.

#### 3. `internal/calculator/calculator.go`

This file contains the actual calculation logic.

It defines the `Calculate()` function, which accepts:

- First operand (`a`)
- Second operand (`b`)
- Mathematical operator (`op`)

The function uses a `switch` statement to determine which operation to perform.

Supported operations:

| Operator | Operation |
|---|---|
| `+` | Addition |
| `-` | Subtraction |
| `*` | Multiplication |
| `/` | Division |
| `%` | Modulo |

The function returns two values:

- The calculated result.
- An error if the operation cannot be performed.

For example, division by zero returns an error instead of attempting an invalid calculation.

This separation keeps the business logic independent of the command-line interface.

#### 4. `internal/calculator/calculator_test.go`

This file contains unit tests for the calculator package.

It uses Go's built-in `testing` package.

The tests verify:

- Addition works correctly.
- Subtraction works correctly.
- Multiplication works correctly.
- Division works correctly.
- Division by zero returns an error.
- Unsupported operators return an error.

It uses table-driven testing, where multiple test cases are defined in a single structure and executed using a loop.

This makes the tests easier to maintain and extend.

---

## How the Application Works

The application follows a simple flow:

1. The user starts the program.
2. The `main()` function displays the calculator interface.
3. The user enters the first number.
4. The user selects a mathematical operator.
5. The user enters the second number.
6. The main application calls `Calculate()` from the calculator package.
7. The calculator performs the requested operation.
8. The result or error is returned to the main application.
9. The application displays the output.
10. The user can continue calculating or exit.

### Application Flow

```text
        User
          |
          v
     cmd/main.go
          |
          v
   Read User Input
          |
          v
  calculator.Calculate()
          |
          v
    Switch Operator
          |
     +----+----+
     |    |    |
     v    v    v
   Add  Subtract Multiply
     |    |    |
     +----+----+
          |
          v
   Return Result/Error
          |
          v
    Display Output
          |
          v
     Continue / Exit
```

---

## Installation and Execution

### Prerequisites

- Go installed on your system.
- Git installed on your system.

### Clone the Repository

```bash
git clone https://github.com/Anujmishra2005/go-smart-calculator.git

cd go-smart-calculator
```

### Run the Application

```bash
go run ./cmd
```

### Run Unit Tests

```bash
go test ./...
```

### Run Tests with Detailed Output

```bash
go test -v ./...
```

### Format the Code

```bash
go fmt ./...
```

---

## Go Concepts Learned

Through this project, the following Go concepts are demonstrated:

- Variables and constants
- Data types
- Functions and return values
- Conditional statements
- Switch statements
- Packages and modules
- Structuring Go applications
- Standard library usage
- Reading command-line input
- Type conversion
- Error handling
- Multiple return values
- Unit testing
- Table-driven tests
