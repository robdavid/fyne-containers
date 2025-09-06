package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

const AppWindowName = "LogTrack"

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow(AppWindowName)
	myWindow.SetMaster()

	// Create some dummy content
	spacer := canvas.NewRectangle(color.Transparent)
	spacer.SetMinSize(fyne.NewSize(800, 600))

	message := canvas.NewText("Test application", color.NRGBA{63, 63, 255, 255})

	message.TextSize = 22
	message.TextStyle.Bold = true
	message.TextStyle.Monospace = false

	messageBox := container.NewCenter(message)
	content := container.NewStack(spacer, messageBox)

	myWindow.SetContent(content)
	myWindow.ShowAndRun()
}
