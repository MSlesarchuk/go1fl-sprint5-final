// Package personaldata содержит структуру с данными пользователя и выводит их.
package personaldata

import (
	"fmt"
)

// Personal содержит имя, вес, рост пользователя.
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Print выводит данные пользователя.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f\nРост: %.2f\n", p.Name, p.Weight, p.Height)
}
