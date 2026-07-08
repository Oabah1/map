package main

import "fmt"

// Structs
type rectangle struct {
	width  float64
	height float64
}

type Person struct {
	name string
	age  int
}

type Company struct {
	companyName string
	employee    Person
}

// Methods
func (r rectangle) area() float64 {
	return r.width * r.height
}

func (r rectangle) perimeter() float64 {
	return 2 * (r.width + r.height)
}

func main() {
	// 1. Declaration
	a := rectangle{width: 5.0, height: 3.0}
	fmt.Println("width:", a.width)
	fmt.Println("height:", a.height)

	// 2. Methods
	fmt.Println("area:", a.area())
	fmt.Println("perimeter:", a.perimeter())

	// 3. Nested Structs
	c := Company{
		companyName: "Google",
		employee:    Person{name: "Alice", age: 30},
	}
	fmt.Println("company:", c.companyName)
	fmt.Println("employee:", c.employee.name)
	fmt.Println("age:", c.employee.age)

	// 4. Slice of Structs

	people := []Person{
		{name: "Alice", age: 20},
		{name: "sanctus", age: 28},
		{name: "ekum", age: 24},
	}
	for _, i := range people {
		fmt.Println(i.name, i.age)
	}
	// 5. Updating Fields
	fmt.Println("before width:", a.width)
	a.width = 10.0 // ← update the field
	fmt.Println("after width:", a.width)
	fmt.Println("new area:", a.area()) // ← uses the new width automatically
	// 6. Structs with Maps
	contacts := map[string]Person{
		"alice":   {name: "Alice", age: 20},
		"sanctus": {name: "sanctus", age: 28},
		"ekum":    {name: "ekum", age: 24},
	}

	// lookup
	fmt.Println(contacts["alice"])

	// ok pattern
	if p, ok := contacts["sanctus"]; ok {
		fmt.Println("found:", p.name, p.age)
	} else {
		fmt.Println("not found")
	}
}
