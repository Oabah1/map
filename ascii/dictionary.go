package main
import (
	"fmt"
	"os"
)
func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <string>")
		return
	}
	letters := map[string]string{
		"A": "Apple",
		"B": "Ball",
		"C": "Cat",
	}
	str := os.Args[1]
	for _, ch := range str {
		val, exists := letters[string(ch)]
		if exists {
			fmt.Println(val)
		} else {
			fmt.Printf("%c Not Found\n", ch)
		}
	}
}