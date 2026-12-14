package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

type Friend interface {
	SayHello()
}

func (p *Person) SayHello() {
	fmt.Println("Hello,", p.Name)
}

func Greet(f Friend) {
	f.SayHello()
}

type Dog struct{}

func (d *Dog) SayHello() {
	fmt.Println("Woof!")
}

func main() {
	// Basic types
	x := "Hello world"
	z := int(42)
	fmt.Printf("%q %d\n", x, z)

	// Slices and maps
	s := make([]string, 0)
	m := make(map[string]string)
	s = append(s, "some string")
	m["some key"] = "some value"
	m["other key"] = "it's a secret"

	for _, _s := range s {
		fmt.Printf("%q\n", _s)
	}
	for _k, _v := range m {
		fmt.Printf("%q => %q\n", _k, _v)
	}

	// Pointers
	count := int(69)
	ptr := &count
	fmt.Println(*ptr)
	*ptr = 100
	fmt.Println(count)

	// Structs
	guy := new(Person)
	guy.Name = "Dave"
	guy.SayHello()

	// Interfaces
	Greet(guy)
	dog := new(Dog)
	Greet(dog)

	// Control structures
	if x == "1" {
		fmt.Println("X is equal to 1")
	} else {
		fmt.Println("X is not equal to 1")
	}

	switch x {
	case "foo":
		fmt.Println("Found foo")
	case "bar":
		fmt.Println("Found bar")
	default:
		fmt.Println("Found nothing!")
	}
}
