package main

import "fmt"

func main() {

	// Declaration style 1 - using make
	name1 := make(map[string]string)
	name1["john"] = "blue"
	name1["sarah"] = "red"
	fmt.Println(name1)

	// Declaration style 2 - using literal
	name2 := map[string]string{
		"john":  "blue",
		"sarah": "red",
	}
	fmt.Println(name2)

	// 2. Reading
	colour := name2["john"]
	fmt.Println(colour)
	colour1 := name2["sarah"]
	fmt.Println(colour1)
	// 3. ok pattern

	colour, ok := name2["john"]
	fmt.Println(colour, ok)

	colour2, ok2 := name2["sarah"]
	fmt.Println(colour2, ok2)

	// 4. the if ok pattern

	if colour, ok := name2["john"]; ok {
		fmt.Println("found", colour)
	} else {
		fmt.Println("not found")
	}

	// 5. deleting keys

	fmt.Println(name2) // before
	delete(name2, "john")
	fmt.Println(name2) // after

	// 6. looping method
	name2["john"] = "blue"
	for person, colour := range name2 {
		fmt.Println(person + "'s favourite colour is " + colour)
	}

	// 7. lenght with pattern

	fmt.Println("Length:", len(name2))

	// add non existing name

	name2["mike"] = "mike"
	fmt.Println("Length:", len(name2))

	delete(name2, "sarah")
	fmt.Println("Length:", len(name2))

	// 8. map with value

	ages := map[string]int{
		"john":  20,
		"sarah": 30,
		"mike":  40,
	}

	for person, age := range ages {
		fmt.Println(fmt.Sprintf("%s is %d years old", person, age))
	}

	// 9. map with slice value

	hobbies := map[string][]string{
		"john":  {"singing", "dancing"},
		"sarah": {"writing", "reading"},
	}

	for person, hobby := range hobbies {
		fmt.Println(person + "'s hobbies: " + fmt.Sprintf("%v", hobby))
	}

	// 10. nested loop with maps

	students := map[string][]int{
		"john":  {70, 80, 90},
		"sarah": {40, 50, 60},
	}

	for person, marks := range students {
		total := 0
		for _, students := range marks {
			total += students
		}
		average := total / len(marks)
		fmt.Println(fmt.Sprintf("%s's average score is %d", person, average))
	}
}
