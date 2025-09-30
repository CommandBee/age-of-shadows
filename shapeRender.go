package main

import (
	"github.com/gdamore/tcell/v2"
)

// takes in start and end x and render line between points
func drawHLine(sX, eX int, y int, screen tcell.Screen) {
	for x := sX; x <= eX; x++ {
		screen.SetContent(x, y, '#', nil, tcell.StyleDefault)
	}
}

// takes in start and end y and render line between points
func drawVLine(sY, eY int, x int, screen tcell.Screen) {
	for y := sY; y <= eY; y++ {
		screen.SetContent(x, y, '#', nil, tcell.StyleDefault)

	}
}

// takes in start and end pos and uses line function to create rectangle
func drawRect(sX, sY int, W, H int, screen tcell.Screen) {
	// render horizontal lines
	drawHLine(sX, sX+W, sY, screen)
	drawHLine(sX, sX+W, sY+H, screen)

	// render vertical lines
	drawVLine(sY, sY+H, sX, screen)
	drawVLine(sY, sY+H, sX+W, screen)
}
