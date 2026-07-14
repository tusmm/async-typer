package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// Structs to represent async typer data
type Lobby struct {
	// each lobby should have a RacerData
	// RacerData will contain a score and a RaceReplay
	ID				  int
	Name			  string
	DataOfRacers  	  []RacerData // `json:"dataOfracers"`
	LobbyLifetimeDays int	  	  // `json:"lobbyLifetime"` 
	LobbyCreatedDate  time.Time
}

type RacerData struct {
	/* RacerData should contain things like
		username
		words per minute
		keyboard: string | null
		current date time
		RaceReplay: replay | null
	*/
	ID		 int
	Username string
	WPM		 int
	Keyboard string
	RaceDate time.Time 
	Replay   RaceReplay
}

type Timestamp struct {
	// timestamp in SS.MS
	SecondCount 	int
	MilisecondCount int
}

type Action struct {
	// Represents a single action and when it was done
	ExecutedAction int // this will be mapped as 0 = a --> 26 = z
	TimeOfAction   Timestamp
}

type RaceReplay struct {
	// this is probably a list of actions with a stopwatch time attached 
	Actions []Action
}

func currrentTimeUTC() {
	return time.Now().UTC()
}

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

