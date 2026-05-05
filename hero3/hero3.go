package main

import (
	"fmt"
	"math/rand"
)

type Hero struct {
	Health int
}

func main() {
	var hero Hero
	hero.Health = 100

	hero.Attack()
	hero.Heal()
}

func (h *Hero) Attack() {
	attack := rand.Intn(99)
	if attack <= h.Health {
		h.Health -= attack
		fmt.Println(h.Health)
		
	} else {
		fmt.Println(0)
	}
}

func (h *Hero) Heal() {
	heal := rand.Intn(99)
	if h.Health + heal >= 100 {
		h.Health = 100
		fmt.Println("Health cannot exceed 100")
	} else {
		h.Health += heal
	}
}
