package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
)

func main() {
	getMid(os.Stdin, os.Stdout)
}

func getMid(r io.Reader, w io.Writer) {
	numbers := make([]int, 3)
	for i := range len(numbers) {
		if _, err := fmt.Fscan(r, &numbers[i]); err != nil {
			log.Fatal(err)
		}
	}
	slices.Sort(numbers)
	fmt.Fprint(w, numbers[1])
}
