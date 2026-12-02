package main
import "fmt"

func main() {
	var a, b int
	for true {
		fmt.Scan(&a, &b)
		if a == 0 && b == 0 {
			break
		}
		fmt.Printf("%d\n", a+b)
	}
}

