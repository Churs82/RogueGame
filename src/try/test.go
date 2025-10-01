package main

import (
	"fmt"
)

type Parent struct {
	name string
	age int
}

func (p *Parent) SetName(name string) {
	p.name = name
}

func (p *Parent) SetAge(age int) {
	p.age = age
}

func (p *Parent) GetName() string {
	return p.name
}

func (p *Parent) GetAge() string {
	return fmt.Sprintf("%d", p.age)
}

//Child structure with overloaded method GetAge()
type Child struct {
	Parent
}

func (c *Child) GetAge() string {
	return fmt.Sprintf("%d years old", c.age)
}

//inteface to work with both Child and Parent. Need only getters for Print... functions
type iChild interface {
	GetAge() string
	GetName() string
}
 
func PrintAge(ic iChild) {
	fmt.Println(ic.GetAge())
}

func PrintName(ic iChild) {
	fmt.Println(ic.GetName())
}
func main() {
	mc := Child{}
	mc.SetName("John")
	mc.SetAge(30)
	
	mp := Parent{}
	mp.SetName("John")
	mp.SetAge(60)

	PrintName(&mc)
	PrintAge(&mc)
	PrintName(&mp)
	PrintAge(&mp)
	
}