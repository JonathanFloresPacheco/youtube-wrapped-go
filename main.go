package main

import "fmt"

func main() {
	fmt.Println("📂 Leyendo historial de YouTube...")

	// Asegúrate de que el archivo html esté en la misma carpeta y se llame así
	entries, err := ParseHistory("watch-history.html")
	if err != nil {
		panic(fmt.Sprintf("Error leyendo archivo: %v", err))
	}

	fmt.Printf("✔ Se encontraron %d entradas crudas.\n", len(entries))
	fmt.Println("⚙  Analizando y filtrando anuncios...")

	stats := GenerateStats(entries)

	fmt.Printf("✔ Análisis completado sobre %d videos reales.\n", stats.Total)
	fmt.Println("📝 Generando reportes...")

	GenerateReport(stats)
	ExportWrapped(stats)

	fmt.Println("✨ ¡Listo! Abre 'wrapped-report-final.txt' para ver tu resumen.")
}
