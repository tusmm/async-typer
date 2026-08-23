package main

import (
	"fmt"
)


func createRacerData(
	username string, 
	wpm int, 
	keyboard string, 
	replay RaceReplay
) {
	var racerData RacerData = RacerData{
		Username: username,
		WPM: wpm,
		Keyboard: keyboard,
		RaceDate: currentTimeUTC(),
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
	var lobby Lobby := Lobby{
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

func printScoreboard(
	lobbyID int
) {
	// loop through the slice and print out the saved scores
	var scoreboard []Lobby = globalLobbyMap[lobbyID]
	// TODO: NEED TO SORT
	for _, racerData := range scoreboard {
		fmt.Println("%v", racerData)
	}
}

func expireLobby(
	lobbyID int
) {
	// probably save it for another day? but don't allow writes
	// run this like every night, implement this with the database
	delete(globalLobbyMap, lobbyID)
}

func shareLobby(
	lobbyID int
) {
	// need to figure out how to generate a link
	fmt.Println("Shared lobby! %d", lobbyID)
}
