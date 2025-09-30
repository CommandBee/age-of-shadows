package main

import (
	"log"

	"github.com/gdamore/tcell/v2"
)

func main() {
	screen, err := tcell.NewScreen()
	if err != nil {
		log.Fatal(err)
	}
	defer screen.Fini()

	err = screen.Init()
	if err != nil {
		log.Fatal(err)
	}

	// init rooms
	rooms := genRooms()

	running := true
	for running {
		// draw logic

		screen.Clear()

		// draw rooms
		for _, room := range rooms {
			drawRect(room.xPos, room.yPos, room.width, room.height, screen)
		}

		screen.Show()

		// getting the event
		ev := screen.PollEvent()
		// check event type
		switch ev := ev.(type) {
		case *tcell.EventKey:
			// checking the event key
			switch ev.Rune() {
			case rune(tcell.KeyEsc):
			running = false

		case 'r':
			rooms = genRooms()
		}
		}
}
}

