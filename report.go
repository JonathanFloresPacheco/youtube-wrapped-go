package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

type Pair struct {
	Key   string
	Value int
}

func getTop(m map[string]int, n int) []Pair {
	var ss []Pair
	for k, v := range m {
		ss = append(ss, Pair{k, v})
	}
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})
	if len(ss) > n {
		return ss[:n]
	}
	return ss
}

func GenerateReport(stats *Stats) {
	f, _ := os.Create("wrapped-report-real.txt")
	defer f.Close()

	contentViews := stats.Total - stats.AdsCount

	fmt.Fprintf(f, "========================================\n")
	fmt.Fprintf(f, "   🎬  YOUTUBE WRAPPED (SIN CENSURA)  \n")
	fmt.Fprintf(f, "========================================\n\n")

	// SECCIÓN 1: LA VERDAD SOBRE LOS NÚMEROS
	fmt.Fprintf(f, "📊 RESUMEN GENERAL:\n")
	fmt.Fprintf(f, "   Total de registros procesados: %d\n", stats.Total)
	fmt.Fprintf(f, "   ✅ Videos reales (Contenido):  %d\n", contentViews)
	fmt.Fprintf(f, "   📢 Anuncios (Ads detectados):  %d  <-- Esos eran los 'Desconocidos'\n\n", stats.AdsCount)

	// SECCIÓN 2: LO QUE REALMENTE TE INTERESA (PALABRAS CLAVE)
	fmt.Fprintf(f, "🧠 TUS TEMAS (Top Keywords detectadas):\n")
	fmt.Fprintf(f, "   (Estas palabras definen tu año automáticamente)\n")
	for i, p := range getTop(stats.ByWord, 15) {
		fmt.Fprintf(f, "   %d. %s (%d veces)\n", i+1, strings.ToUpper(p.Key), p.Value)
	}
	fmt.Fprintf(f, "\n")

	// SECCIÓN 3: TOP CANALES
	fmt.Fprintf(f, "🏆 TOP CREADORES:\n")
	for i, p := range getTop(stats.ByChannel, 10) {
		fmt.Fprintf(f, "   %d. %s (%d plays)\n", i+1, p.Key, p.Value)
	}
	fmt.Fprintf(f, "\n")

	// SECCIÓN 4: TOP VIDEOS
	fmt.Fprintf(f, "💿 VIDEOS MÁS REPETIDOS:\n")
	for i, p := range getTop(stats.ByTitle, 10) {
		fmt.Fprintf(f, "   %d. %s (%d plays)\n", i+1, p.Key, p.Value)
	}
	fmt.Fprintf(f, "\n")

	fmt.Println("✔ Reporte generado: wrapped-report-real.txt")
}
