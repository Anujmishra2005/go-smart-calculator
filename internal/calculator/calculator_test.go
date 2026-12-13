
package calculator

import "testing"

func TestCalculate(t *testing.T) {
    tests := []struct {
        name string
        a float64
        b float64
        op string
        want float64
        wantErr bool
    }{
        {"Addition", 10, 5, "+", 15, false},
        {"Subtraction", 10, 5, "-", 5, false},
        {"Multiplication", 10, 5, "*", 50, false},
        {"Division", 10, 5, "/", 2, false},
        {"DivisionByZero", 10, 0, "/", 0, true},
        {"InvalidOperator", 10, 5, "^", 0, true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := Calculate(tt.a, tt.b, tt.op)

            if (err != nil) != tt.wantErr {
                t.Fatalf("unexpected error: %v", err)
            }

            if !tt.wantErr && got != tt.want {
                t.Errorf("got %v, want %v", got, tt.want)
            }
        })
    }
}
