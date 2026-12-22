package main

import (
	"encoding/json"
	"log"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type NotifIn struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

var myApp fyne.App

func grabNotif(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var notifIn NotifIn
	if err := json.NewDecoder(r.Body).Decode(&notifIn); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	myApp.SendNotification(fyne.NewNotification(notifIn.Title, notifIn.Body))
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	myApp = app.New()
	myApp.SetIcon(theme.InfoIcon())

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api", grabNotif)

	go func() {
		log.Println("Server listening on :5370...")
		log.Fatal(http.ListenAndServe(":5370", mux))
	}()

	myWindow := myApp.NewWindow("Notification Demo")

	curlCmd := `curl -X POST http://localhost:5370/api \
  -H 'Content-Type: application/json' \
  -d '{"title":"Hello","body":"Sent from curl"}'`

	title := widget.NewLabelWithStyle("Send a test notification", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	hint := widget.NewLabel("Run this command in a terminal:")
	example := widget.NewLabel(curlCmd)
	example.TextStyle = fyne.TextStyle{Monospace: true}
	example.Wrapping = fyne.TextWrapWord

	copyBtn := widget.NewButton("Copy command", func() {
		myApp.Clipboard().SetContent(curlCmd)
	})
	trayHint := widget.NewLabel("Closing the window keeps the app running in the system tray.")

	myWindow.SetContent(container.NewPadded(container.NewVBox(title, hint, example, copyBtn, trayHint)))
	myWindow.Resize(fyne.NewSize(560, 280))
	if desk, ok := myApp.(desktop.App); ok {
		desk.SetSystemTrayIcon(theme.InfoIcon())
		desk.SetSystemTrayMenu(fyne.NewMenu("Notification Demo",
			fyne.NewMenuItem("Show window", func() {
				myWindow.Show()
				myWindow.RequestFocus()
			}),
			fyne.NewMenuItem("Hide window", myWindow.Hide),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Quit", myApp.Quit),
		))
		desk.SetSystemTrayWindow(myWindow)
		myWindow.SetCloseIntercept(myWindow.Hide)
	}

	myWindow.ShowAndRun()

	myApp.Run()
}
