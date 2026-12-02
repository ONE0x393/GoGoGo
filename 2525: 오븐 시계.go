package main

import "fmt"

type clock struct {
	Hours   int
	Minutes int
}

func (c *clock) AddMinutes(new_min int) {
	c.Minutes += new_min

	c.Hours += (c.Minutes / 60)
	c.Minutes %= 60
	c.Hours %= 24
}

func (c clock) Print() {
	fmt.Printf("%d %d\n", c.Hours, c.Minutes)
}

func main() {
	var c clock
	var m int
	fmt.Scanf("%d %d\n", &c.Hours, &c.Minutes)
	fmt.Scanf("%d", &m)

	c.AddMinutes(m)
	c.Print()
}

