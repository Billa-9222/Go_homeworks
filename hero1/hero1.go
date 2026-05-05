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
	hero = Attack(hero)
	fmt.Println(hero)
	hero = Heal(hero)
}

func Attack(hero Hero) Hero{
	attack := rand.Intn(99)
	if attack <= hero.Health {
		hero.Health -= attack
		fmt.Println(hero.Health)
	} else {
		fmt.Println(0)
	}
	return hero
}

func Heal(hero Hero) Hero {
	heal := rand.Intn(99)
	if hero.Health + heal > 100 {
		hero.Health = 100
		fmt.Println("Health cannot exceed 100")
	} else {
		hero.Health += heal
	}
	return hero
}

