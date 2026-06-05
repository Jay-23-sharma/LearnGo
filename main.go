//Task 1 by chatgpt to design a student package and fill data and do operations in it

package main

import (
	"fmt"
	"math"
)

type Shapes interface {
	Area() float64
}

type Rectangle struct {
	length  float64
	breadth float64
}

func (r Rectangle) Area() float64 {
	return r.length * r.breadth
}

type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

type Triangle struct {
	side float64
}

func (t Triangle) Area() float64 {
	return (math.Sqrt(3) / 4) * t.side * t.side
}

func main() {
	circle := Circle{
		radius: 2.2,
	}
	rec := Rectangle{
		length:  10,
		breadth: 12,
	}
	tri := Triangle{
		side: 4,
	}

	shapes := []Shapes{circle, rec, tri}
	for i := 0; i < len(shapes); i++ {
		fmt.Println(shapes[i].Area())
	}
}
