package main

import (
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2"
	"strconv"
	"sync"
	"time"
)

func main() {
	a := app.New()
	w := a.NewWindow("Digital Stopwatch")

	var mu sync.Mutex
	var seconds int
	var started bool

	label := widget.NewLabel("00:00:00")

	// Ticker to update stopwatch
	ticker := time.NewTicker(time.Second)
	go func() {
		for range ticker.C {
			mu.Lock()
			if started {
				seconds++
				h := seconds / 3600
				m := (seconds % 3600) / 60
				s := seconds % 60
				label.SetText(padZero(h) + ":" + padZero(m) + ":" + padZero(s))
			}
			mu.Unlock()
		}
	}()

	// Start Button
	start := widget.NewButton("Start", func() {
		mu.Lock()
		started = true
		mu.Unlock()
	})

	// Pause Button
	pause := widget.NewButton("Pause", func() {
		mu.Lock()
		started = false
		mu.Unlock()
	})

	// Reset Button
	reset := widget.NewButton("Reset", func() {
		mu.Lock()
		started = false
		seconds = 0
		label.SetText("00:00:00")
		mu.Unlock()
	})

	// UI layout
	buttons := container.NewHBox(start, pause, reset)
	w.SetContent(container.NewVBox(label, buttons))

	w.Resize(fyne.NewSize(300, 180))

	// Stop ticker when app exits
	w.SetCloseIntercept(func() {
		ticker.Stop()
		w.Close()
	})

	w.ShowAndRun()
}

func padZero(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
