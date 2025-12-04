package main

import (
	"encoding/json"
	"os"
)

// Reutilizamos el tipo Pair definido en report.go si están en el mismo paquete
// O lo redefinimos localmente si da error.

type WrappedData struct {
	Total       int         `json:"total"`
	Ads         int         `json:"ads_count"`
	TopWords    []Pair      `json:"top_topics"` // Nuevo
	TopChannels []Pair      `json:"top_channels"`
	TopVideos   []Pair      `json:"top_videos"`
	ByHour      map[int]int `json:"hourly_activity"`
}

func ExportWrapped(stats *Stats) error {
	w := WrappedData{
		Total:       stats.Total,
		Ads:         stats.AdsCount,
		TopWords:    getTop(stats.ByWord, 20), // Exportamos las keywords
		TopChannels: getTop(stats.ByChannel, 20),
		TopVideos:   getTop(stats.ByTitle, 20),
		ByHour:      stats.ByHour,
	}

	data, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("wrapped.json", data, 0644)
}
