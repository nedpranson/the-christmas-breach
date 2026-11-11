package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	f, _ := os.Open("input.txt")
	defer f.Close()

	sum := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		first, last := -1, -1
		for _, c := range sc.Text() {
			if c >= '0' && c <= '9' {
				d := int(c - '0')
				if first == -1 {
					first = d
				}
				last = d
			}
		}
		if first != -1 {
			sum += first*10 + last
		}
	}
	fmt.Println(sum)
}
