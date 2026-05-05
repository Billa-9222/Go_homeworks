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

	Attack(&hero)
	Heal(&hero)
}

func Attack(h *Hero) {
	attack := rand.Intn(99)
	if attack <= h.Health {
		h.Health -= attack 
		fmt.Println(h.Health)
	} else {
		fmt.Println(0)
	}
}

func Heal(h *Hero) {
	heal  := rand.Intn(99)
	if h.Health +heal > 100 {
		h.Health = 100
		fmt.Println("Health cannot exceed 100")
	} else {
		h.Health += heal
	}
}
