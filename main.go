package main

import (
	"fmt"
	"log"
	"net/http"
)


// global lobby "database" for now
var globalLobbyMap = make(map[int][]Lobby)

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
	http.HandleFunc("/writeToScoreboard", writeToScoreboard).Methods("POST")
	http.HandleFunc("/addRacerToScoreboard", addRacerToScoreboard).Methods("POST")
	http.HandleFunc("/printScoreboard", printScoreboard).Methods("GET")
	http.HandleFunc("/expireLobby", expireLobby).METHODS("POST")
	
	fmt.Println("Server starting on port 8080.")
    if err := http.ListenAndServe(":8080", nil); err != nil {
        log.Fatal(err)
    }
}
