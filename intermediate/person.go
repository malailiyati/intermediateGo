package intermediate

import (
	"fmt"
)

type Person struct {
	Name    string
	Address string
	Phone   string
}

func User() {
	user := Person{
		Name:    "Putri",
		Address: "jl bunga",
		Phone:   "0821863873",
	}
	fmt.Printf("Name: %s Address: %s Phone: %s\n", user.Name, user.Address, user.Phone)

}

func NewPerson(name, address, phone string) Person {
	return Person{
		Name:    name,
		Address: address,
		Phone:   phone,
	}
}

func (p *Person) Greet() {
	fmt.Printf("Halo %s\n", p.Name)
}

func (p *Person) UpdateName(newName string) {
	p.Name = newName
}
