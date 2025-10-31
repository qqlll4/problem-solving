package main

import (
	"sort"
)

type Player struct {
	Name    string
	Goals   int
	Misses  int
	Assists int
	Rating  float64
}

func calculateGMRatio(player Player) float64 {
	if player.Misses == 0 {
		return float64(player.Goals)
	}
	return float64(player.Goals) / float64(player.Misses)
}

func (g *Player) calculateRating() {
	if g.Misses != 0 {
		g.Rating = ((float64(g.Assists) / 2) + float64(g.Goals)) / float64(g.Misses)
	} else {
		g.Rating = (float64(g.Assists) / 2) + float64(g.Goals)
	}
}

func NewPlayer(name string, goals, misses, assists int) Player {
	player := Player{Name: name, Goals: goals, Misses: misses, Assists: assists}
	player.calculateRating()
	return player
}

func goalsSort(players []Player) []Player {
	sortedPlayers := make([]Player, len(players))
	copy(sortedPlayers, players)

	sort.Slice(sortedPlayers, func(i, j int) bool {
		if sortedPlayers[i].Goals == sortedPlayers[j].Goals {
			return sortedPlayers[i].Name < sortedPlayers[j].Name
		}
		return sortedPlayers[i].Goals > sortedPlayers[j].Goals
	})
	return sortedPlayers
}

func ratingSort(players []Player) []Player {
	sortedPlayers := make([]Player, len(players))
	copy(sortedPlayers, players)

	sort.Slice(sortedPlayers, func(i, j int) bool {
		if sortedPlayers[i].Rating == sortedPlayers[j].Rating {
			return sortedPlayers[i].Name < sortedPlayers[j].Name
		}
		return sortedPlayers[i].Rating > sortedPlayers[j].Rating
	})
	return sortedPlayers
}

func gmSort(players []Player) []Player {
	sortedPlayers := make([]Player, len(players))
	copy(sortedPlayers, players)

	sort.Slice(sortedPlayers, func(i, j int) bool {
		ratioI := calculateGMRatio(sortedPlayers[i])
		ratioJ := calculateGMRatio(sortedPlayers[j])

		if ratioI == ratioJ {
			return sortedPlayers[i].Name < sortedPlayers[j].Name
		}
		return ratioI > ratioJ
	})
	return sortedPlayers
}
