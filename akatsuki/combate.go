package main

import (
	"math/rand"

	pb "Lab1/proto"
)

type NinjaTeam struct {
	Name   string
	Attack int
	Life   int
}

type Akatsuki struct {
	Name   string
	Attack int
	Life   int
	State  string
}

func StartCombat(team NinjaTeam, enemy *pb.Akatsuki) string {

	println("========================================")
	println("            LOGS DEL COMBATE            ")
	println("========================================")

	println("Comienza el Combate")
	println(team.Name, "vs", enemy.Name)

	teamLife := team.Life
	enemyLife := enemy.Life

	enemy.State = "En Combate"

	for teamLife > 0 && enemyLife > 0 {

		if rand.Float64() < 0.1 {

			println(enemy.Name, "escapó")

			enemy.State = "Localizado"

			println("Combate finalizado")
			return "escape"
		}

		// turno del equipo ninja
		damage := calculateDamage(team.Attack)

		println(team.Name, "atacó")

		if attackHits() {

			enemyLife -= int32(damage)

			println(enemy.Name, "recibe daño, Vida =", enemyLife)

		} else {

			println(enemy.Name, "esquivó el ataque")

		}

		if enemyLife <= 0 {

			println(enemy.Name, "ha sido capturado")

			enemy.State = "Capturado"

			println("Combate finalizado")

			return "captured"
		}

		// turno del akatsuki
		damage = calculateDamage(int(enemy.Attack))

		println(enemy.Name, "atacó")

		if attackHits() {

			teamLife -= damage

			println(team.Name, "recibe daño, Vida =", teamLife)

		} else {

			println(team.Name, "esquivó el ataque")

		}

		if teamLife <= 0 {

			println(team.Name, "ha sido derrotado")

			enemy.State = "Localizado"

			println("Combate finalizado")

			return "lost"
		}
	}

	return "finished"
}

func calculateDamage(attack int) int {

	min := 0.5
	max := 2.0

	multiplier := min + rand.Float64()*(max-min)

	damage := float64(attack) * multiplier

	return int(damage)
}

func attackHits() bool {

	return rand.Float64() < 0.7

}
