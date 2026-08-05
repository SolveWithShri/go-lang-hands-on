package main

import "fmt"

// Interface to define a shape with an area and a method to print the area
type shape interface {
	getArea() float64
}

func printArea(s shape) {
	fmt.Println("Area:", s.getArea())
}

// Triangle struct and its methods
type triangle struct {
	base   float64
	height float64
}

func (t triangle) getArea() float64 {
	return 0.5 * t.base * t.height
}

// Square struct and its methods
type square struct {
	sideLength float64
}

func (s square) getArea() float64 {
	return s.sideLength * s.sideLength
}
