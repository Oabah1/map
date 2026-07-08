package main

import "fmt"

type person struct {
	name string
	age  int
}

type bank struct {
	bankname      string
	accountnumber string
	balance       float64
	accountname   person
}

// deposit method
func (b bank) deposit(amount float64) bank {
	b.balance += amount
	return b
}

// withdraw method
func (b bank) withdraw(amount float64) bank {
	b.balance -= amount
	return b
}

// display method
func (b bank) display() {
	fmt.Println("account name:", b.accountname.name)
	fmt.Println("balance:", b.balance)
}

func main() {
	// create accounts
	acc1 := bank{
		bankname:      "Zenith",
		accountnumber: "0123456789",
		balance:       5000.0,
		accountname:   person{name: "Sanctus", age: 28},
	}
	acc2 := bank{
		bankname:      "GTB",
		accountnumber: "0987654321",
		balance:       3000.0,
		accountname:   person{name: "Alice", age: 20},
	}
	acc3 := bank{
		bankname:      "Opay",
		accountnumber: "0987654345",
		balance:       3000.0,
		accountname:   person{name: "Ekum", age: 24},
	}
	// store in map
	accounts := map[string]bank{
		"0123456789": acc1,
		"0987654321": acc2,
		"0987654345": acc3,
	}
	// deposit
	accounts["0123456789"] = accounts["0123456789"].deposit(2000.0)
	// withdraw
	accounts["0987654321"] = accounts["0987654321"].withdraw(1000.0)
	// ok pattern
	if acc, ok := accounts["0123456789"]; ok {
		fmt.Println("found:", acc.accountname.name, "balance:", acc.balance)
	} else {
		fmt.Println("account not found")
	}
	// loop through all accounts
	for _, acc := range accounts {
		acc.display()
	}
}
