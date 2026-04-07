package main

import (
	"bufio"
	"fmt"
	"os"
)

type Question struct {
	Text    string
	Options []string
	Answer  int
}

type GameState struct {
	PlayerName string
	Points     string
	Questions  []Question
}

func (this *GameState) Init() {
	fmt.Println("Welcome!")
	fmt.Println("Write your name:")

	reader := bufio.NewReader(os.Stdin)
	name, err := reader.ReadString('\n')

	if err != nil {
		panic("reading error")
	}

	this.PlayerName = name

	fmt.Printf("Vamos ao jogo %s!", this.PlayerName)
}

func main() {
	game := &GameState{}
	game.Init()
}
