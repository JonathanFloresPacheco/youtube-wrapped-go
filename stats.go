package main

import (
	"strings"
	"unicode"
)

type Stats struct {
	Total     int
	AdsCount  int // Contador específico de anuncios
	ByChannel map[string]int
	ByTitle   map[string]int
	ByWord    map[string]int // ¡Aquí está la magia dinámica!
	ByMonth   map[string]int
	ByHour    map[int]int
}

func NewStats() *Stats {
	return &Stats{
		ByChannel: make(map[string]int),
		ByTitle:   make(map[string]int),
		ByWord:    make(map[string]int),
		ByMonth:   make(map[string]int),
		ByHour:    make(map[int]int),
	}
}

// Función auxiliar para separar palabras (Tokenizar)
func tokenize(text string) []string {
	// 1. Normalizar
	text = strings.ToLower(text)

	// 2. Separar por caracteres que no sean letras/números
	f := func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsNumber(c)
	}
	words := strings.FieldsFunc(text, f)

	// 3. Filtro de "Stopwords" (palabras vacías en español/inglés)
	stopWords := map[string]bool{
		"de": true, "la": true, "el": true, "en": true, "y": true, "a": true, "que": true,
		"los": true, "del": true, "las": true, "un": true, "por": true, "para": true,
		"con": true, "una": true, "su": true, "al": true, "lo": true, "como": true,
		"video": true, "oficial": true, "official": true, "remix": true, "lyrics": true,
		"letra": true, "ft": true, "feat": true, "vs": true, "shorts": true, "youtube": true,
		"watched": true, "at": true, "pm": true, "am": true,
	}

	var meaningful []string
	for _, w := range words {
		if len(w) > 2 && !stopWords[w] { // Solo palabras de +2 letras
			meaningful = append(meaningful, w)
		}
	}
	return meaningful
}

func GenerateStats(entries []Entry) *Stats {
	s := NewStats()

	for _, e := range entries {
		s.Total++

		if e.IsAd {
			s.AdsCount++
			// Opcional: Si quieres contar palabras de anuncios, quita este continue
			// Pero generalmente ensucian el "Vibe" personal
			continue
		}

		// Conteo normal
		s.ByTitle[e.Title]++

		// Si el canal es desconocido, no lo sumamos al top de canales para no ensuciar,
		// o lo sumamos como "Desconocido" si prefieres verlo.
		if e.Channel != "Desconocido" {
			s.ByChannel[e.Channel]++
		}

		// Análisis de Palabras (Vibe Dinámico)
		keywords := tokenize(e.Title)
		for _, k := range keywords {
			s.ByWord[k]++
		}

		if !e.Time.IsZero() {
			s.ByMonth[e.Time.Format("2006-01")]++
			s.ByHour[e.Time.Hour()]++
		}
	}
	return s
}
