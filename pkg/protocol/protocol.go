// Package protocol for protocol fortimer
package main

import "fmt"

const (
	m1         = 0x50
	m2         = 0x46
	m3         = 0x54
	m4         = 0x2A
	headerSize = 9
)

func main() {
	fmt.Println(string(m1))
	fmt.Println(string(m2))
	fmt.Println(string(m3))
	fmt.Println(string(m4))
}
