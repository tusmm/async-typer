package main

import (
	"fmt"
	"log"
	"net/http"
)


// global lobby "database" for now
var globalLobbyMap = make(map[int][]Lobby)

func createRacerData(
	username string, 
	wpm int, 
	keyboard string, 
	replay RaceReplay
) {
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
	return racerData
}

func createLobby(
	lobbyName string, 
	lobbyLifetimeDays int,
	racerData RacerData
) {
	// create a shareable link hmmm
	// init an empty scoreboard
	// this would have to create a new lobby in database, for now lets do it in objects
	lobby := Lobby{
		ID: generateRandomUUID()
		Name: lobbyName
		DataOfRacers: []RacerData{racerData}
		LobbyLifetimeDays: int
		LobbyCreatedDate: currentTimeUTC()
	}
	
	fmt.Println("Lobby created")

	return lobby
}

func writeToScoreboard(
	racerData Racerdata, 
	lobbyID int
) {
	// write to the lobby
	globalLobbyMap[lobbyID] = racerData
	fmt.Println("Wrote RacerData %v", racerData)
}

func addRacerToScoreboard(
	racerData Racerdata,
	lobbyID int
) {
	globalLobbyMap[lobbyID] = append(globalLobbyMap[lobbyID], racerData)
}

func displayScoreboard(
	lobbyID int,

) {

}

func 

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
