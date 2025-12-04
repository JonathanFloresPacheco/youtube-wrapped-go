package main

import (
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Entry struct {
	Action  string
	Title   string
	Channel string
	URL     string
	IsAd    bool // Solo marcamos, no filtramos
	Time    time.Time
}

func parseTime(raw string) time.Time {
	// Limpieza de caracteres extra
	raw = strings.Trim(raw, "\"")
	raw = strings.TrimSpace(raw)

	// Formatos comunes en Google Takeout
	formats := []string{
		"Jan 2, 2006, 3:04:05 PM MST",
		"Jan 2, 2006, 3:04:05 PM",
		"2 Jan 2006, 15:04:05 MST",
	}

	for _, layout := range formats {
		t, err := time.Parse(layout, raw)
		if err == nil {
			return t
		}
	}
	return time.Time{}
}

func ParseHistory(filePath string) ([]Entry, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	doc, err := goquery.NewDocumentFromReader(f)
	if err != nil {
		return nil, err
	}

	var entries []Entry

	doc.Find(".outer-cell").Each(func(i int, outer *goquery.Selection) {

		fullText := outer.Text()

		// 1. Detectar si es Publicidad (sin borrarlo)
		isAd := false
		if strings.Contains(fullText, "From Google Ads") {
			isAd = true
		}

		content := outer.Find(".content-cell.mdl-typography--body-1").First()
		if content.Length() == 0 {
			return
		}

		links := content.Find("a")
		if links.Length() == 0 {
			return
		}

		// Extraer Video
		videoLink := links.Eq(0)
		title := strings.TrimSpace(videoLink.Text())
		url, _ := videoLink.Attr("href")

		// Extraer Canal (Si no hay link, intentamos buscar texto plano o dejamos Desconocido)
		channel := "Desconocido"
		if links.Length() > 1 {
			channel = strings.TrimSpace(links.Eq(1).Text())
		} else {
			// A veces el canal está en texto plano después de un <br>
			// Lógica simple: si no es link, asumimos que no hay canal oficial linkeado
			if isAd {
				channel = "Publicidad (Google Ads)"
			}
		}

		// Extraer Fecha
		lines := strings.Split(content.Text(), "\n")
		rawDate := ""
		for j := len(lines) - 1; j >= 0; j-- {
			l := strings.TrimSpace(lines[j])
			// Buscamos algo que parezca un año reciente
			if strings.Contains(l, "202") {
				rawDate = l
				break
			}
		}

		t := parseTime(rawDate)

		action := "Watched"
		if strings.Contains(fullText, "Searched for") {
			action = "Searched"
		}

		entries = append(entries, Entry{
			Action:  action,
			Title:   title,
			Channel: channel,
			URL:     url,
			IsAd:    isAd,
			Time:    t,
		})
	})

	return entries, nil
}
