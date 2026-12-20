package personaldata

import "fmt"

// Personal содержит личные данные пользователя.
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Print выводит личные данные пользователя в stdout.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f\nРост: %.2f\n", p.Name, p.Weight, p.Height)
}
