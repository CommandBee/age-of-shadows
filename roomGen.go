package main

import "math/rand"

// create array with room dimentions
// iterate threw  array assining random position offsets
// draw rooms to screen

type Room struct {
	xPos   int
	yPos   int
	width  int
	height int
}

func genRooms() []Room {
	numRooms := rand.Intn(3) + 5
	rooms := make([]Room, numRooms)

	for i := range numRooms{
		rooms[i] = Room{
			xPos: rand.Intn(80),
			yPos: rand.Intn(24),
			width: rand.Intn(22) + 4,
			height: rand.Intn(4) + 4,
		}
	}
	return rooms
}
