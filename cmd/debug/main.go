package main

import (
	"fmt"
	"github.com/ivanmolinarebolledo/mirash/parser"
)

func main() {
	src := []byte("fib n = if n <= 1 then n else fib (n - 1) + fib (n - 2)\n\ndouble x = x * 2\n\nmain = let\n  a = fib 10\n  b = double a\n  in b\n")
	laid := parser.InsertLayout(src)
	fmt.Printf("%s\n---\n%q\n", string(laid), string(laid))
}
