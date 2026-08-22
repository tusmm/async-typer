package main

import (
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
