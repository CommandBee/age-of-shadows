package main

import "math/rand"

// create array with room dimentions
// iterate threw  array assining random position offsets
// draw rooms to screen

type Room struct {
	xPos   int
	yPos   int
	Width  int
	Height int
}

func isOverlap(a, b Room) bool {
	return a.xPos < b.xPos+b.Width &&
		a.xPos+a.Width > b.xPos &&
		a.yPos < b.yPos+b.Height &&
		a.yPos+a.Height > b.yPos
}

func genRooms() []Room {
	numRooms := rand.Intn(3) + 5
	rooms := make([]Room, 0, numRooms)

//	for i := range rooms{
//		rooms[i] = Room{
//			xPos: rand.Intn(80),
//			yPos: rand.Intn(24),
//			Width: rand.Intn(22) + 4,
//			Height: rand.Intn(4) + 4,
//		}
//	}

		for len(rooms) < numRooms {
			w := rand.Intn(22) + 4
			h := rand.Intn(4) + 4
			x := rand.Intn(80 - w)
			y := rand.Intn(24 - h)

			newRoom := Room{xPos: x, yPos: y, Width: w, Height: h}

//			newRoom := Room{
//				xPos: rand.Intn(80),
//				yPos: rand.Intn(24),
//				Width: rand.Intn(22) + 4,
//				Height: rand.Intn(4) + 4,
//			}
			ok := true
			for _, r := range rooms {
				if isOverlap(newRoom, r) {
					ok = false
					break
				}
			}

			if ok {
				rooms = append(rooms, newRoom)
			}
		}

	return rooms
}
