# 🎬 YouTube Wrapped Generator (Go + HTML5)

![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![HTML5](https://img.shields.io/badge/html5-%23E34F26.svg?style=for-the-badge&logo=html5&logoColor=white)
![CSS3](https://img.shields.io/badge/css3-%231572B6.svg?style=for-the-badge&logo=css3&logoColor=white)

Transform your raw Google Takeout data into a **fully animated, Spotify-Wrapped style experience**. 

This tool parses your `watch-history.html`, filters out the noise (ads, removed videos), analyzes your viewing habits using Natural Language Processing (tokenization) for keywords, and presents it in a "Cyberpunk" web dashboard.

## ✨ Features

* **🚀 Blazing Fast Parser:** Written in Go to process huge HTML files (100MB+) in milliseconds.
* **🧠 Smart Ad Detection:** Automatically identifies and separates Google Ads from real content.
* **🤖 Dynamic Keyword Extraction:** No hardcoded categories. The tool tokenizes titles to discover your *actual* interests (e.g., "Docker", "Reggaeton", "Minecraft") dynamically.
* **📊 JSON Export:** Generates a clean `wrapped.json` data file.
* **🎨 Cyberpunk UI:** A responsive, slide-based web interface with glitch effects, progress bars, and floating animations.
* **🔒 Privacy First:** Everything runs 100% locally. Your data never leaves your machine.

## 📦 Prerequisites

* **Go** (Golang) 1.20+ installed.
* **Python 3** (Optional, just to serve the HTML locally).
* Your YouTube Data (`watch-history.html`).

## 🛠️ How to Use

### 1. Get your Data
1. Go to [Google Takeout](https://takeout.google.com/).
2. Deselect all, then select only **YouTube and YouTube Music**.
3. Click "Multiple formats" and choose **HTML** for history.
4. Download and extract the zip.
5. Copy the file `watch-history.html` to the root of this project.

### 2. Run the Analyzer (Backend)
Run the Go program to parse the HTML and generate the stats.

```bash
# Install dependencies
go mod tidy

# Run the analyzer
go run .