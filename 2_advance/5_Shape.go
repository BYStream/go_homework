// 题目 ：定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。
// 考察点 ：接口的定义与实现、面向对象编程风格。
package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return (r.Height + r.Width) * 2
}

func (r Circle) Area() float64 {
	return r.Radius * r.Radius * math.Pi
}

func (r Circle) Perimeter() float64 {
	return r.Radius * 2 * math.Pi
}

func main() {
	re := Rectangle{Width: 5, Height: 3}
	ci := Circle{Radius: 4}

	var shape Shape
	shape = re
	fmt.Println("Rectangle's Area is:", shape.Area(), "Rectangle's Perimeter is:", shape.Perimeter())
	shape = ci
	fmt.Println("Circle's Area is:", shape.Area(), "Circle's Perimeter is:", shape.Perimeter())
}
