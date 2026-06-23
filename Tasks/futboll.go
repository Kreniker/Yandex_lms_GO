package main

import "sort"

type Player struct {
	Name    string
	Goals   int
	Misses  int
	Assists int
	Rating  float64
}

func (p *Player) calculateRating() {
	var r float64 = float64(p.Goals) + float64(p.Assists)/2
	if p.Misses == 0 {
		p.Rating = r
	} else {
		p.Rating = r / float64(p.Misses)
  }
}
func NewPlayer(name string, goals, misses, assists int) Player {
	p := Player{Name: name, Goals: goals, Misses: misses, Assists: assists, Rating: 0}
	p.calculateRating()
	return p
}
func goalsSort(players []Player) []Player {
	n := len(players)
	newPlayers := make([]Player, n)
	for i := 0; i < n; i++ {
		newPlayers[i] = players[i]
	}
	sort.Slice(newPlayers, func(i, j int) bool {
		if newPlayers[i].Goals == newPlayers[j].Goals {
			return newPlayers[i].Name < newPlayers[j].Name
		}
		return newPlayers[i].Goals > newPlayers[j].Goals
	})
	return newPlayers
}

func ratingSort(players []Player) []Player {
	n := len(players)
	newPlayers := make([]Player, n)
	for i := 0; i < n; i++ {
		newPlayers[i] = players[i]
	}
	sort.Slice(newPlayers, func(i, j int) bool {
		if newPlayers[i].Rating == newPlayers[j].Rating {
			return newPlayers[i].Name < newPlayers[j].Name
		}
		return newPlayers[i].Rating > newPlayers[j].Rating
	})
	return newPlayers
}
func gmSort(players []Player) []Player {
	n := len(players)
	newPlayers := make([]Player, n)
	for i := 0; i < n; i++ {
		newPlayers[i] = players[i]
	}
	sort.Slice(newPlayers, func(i, j int) bool {
		mi := newPlayers[i].Misses
		if mi == 0 {
			mi = 1
		}
		mj := newPlayers[j].Misses
		if mj == 0 {
			mj = 1
		}
		if newPlayers[i].Goals/mi == newPlayers[j].Goals/mj {
			return newPlayers[i].Name < newPlayers[j].Name
		}
		return newPlayers[i].Goals/mi > newPlayers[j].Goals/mj
	})
	return newPlayers
}
