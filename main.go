package main

import (
	"github.com/rivo/tview"
)

func main() {
	app := tview.NewApplication()

	box1 := tview.NewTextView().
		SetText("GoFile").
		SetTitle("GoFile").
		SetBorder(true).
		SetTitleAlign(tview.AlignLeft)

	box2 := tview.NewTextView().
		SetText("GoFile").
		SetTextAlign(tview.AlignCenter).
		SetBorder(true).
		SetTitle("GoFile")

	flex := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(box1, 0, 1, false).
		AddItem(box2, 0, 1, false)

	if err := app.SetRoot(flex, true).Run(); err != nil {
		panic(err)
	}
}
