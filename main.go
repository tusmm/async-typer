package main

import (
	"fmt"
	"log"
	"net/http"
)


func createRacerData(username string, wpm int, keyboard string, replay RaceReplay) {
	now := currentTimeUTC()
	racerData := RacerData{
		Username: username,
		WPM: wpm,
		Keyboard: keyboard,
		RaceDate: now,
		Replay: replay
	}
	fmt.Println("RacerData created")

	// save this somewhere
}

func createLobby(lobbyName string, lobbyLifetimeDays int) {
	fmt.Println("Lobby created")
	// create a shareable link hmmm
	// init an empty scoreboard
	// this would have to create a new lobby in database, for now lets do it in objects
	lobby := Lobby{
		ID: generateRandomUUID()
	}

}

func writeToScoreboard(racerData Racerdata, lobbyID int) {
	fmt.Println("Wrote RacerData %v", racerData)

}

func helloWorld(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello world~!")
} 

func baseHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server is running")
}

func main() {
	http.HandleFunc("/", baseHandler).Methods("GET")
	http.HandleFunc("/hello", helloWorld).Methods("GET")
	http.HandleFunc("/createRacerData", createRacerData).Methods("POST") // may not need this
	http.HandleFunc("/createLobby", createLobby).Methods("POST")

	fmt.Println("Server starting on port 8080.")
    if err := http.ListenAndServe(":8080", nil); err != nil {
        log.Fatal(err)
    }
}
