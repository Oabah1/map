package main

// import (
// 	"fmt"
// 	"os"
// 	"strings"
// )

// func main() {

// 	if len(os.Args) != 2 {
// 		fmt.Println("error: please provide a word")
// 		return
// 	}

// 	word := strings.ToLower(os.Args[1])
// 	if os.Args[1] == "data.txt" {
// 		data, err := os.ReadFile(os.Args[1])
// 		if err != nil {
// 			fmt.Println(err)
// 			return
// 		}
// 		if len(data) == 0 {
// 			fmt.Println("An Empty Data File")
// 		}
// 		word = strings.ToLower(string(data))
// 	}

// 	result := make(map[string]int)

// 	for _, ch := range word {
// 		result[string(ch)]++
// 	}

// 	for key, value := range result {
// 		fmt.Printf("%s -> %d\n", key, value)
// 	}

// }
