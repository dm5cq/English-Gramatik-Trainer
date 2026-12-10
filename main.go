// TenseTrainer – Englische Zeitformen üben
// Idee und Prompt: Stefan J. Kaiser DM5CQ / OE8KKS · Umsetzung: Claude (Anthropic)
// Lizenz: PolyForm Noncommercial 1.0.0
//
// Ein einziges Programm für zwei Zwecke:
//   Desktop:  TenseTrainer.exe            → öffnet die App in einem eigenen Fenster
//   Server:   TenseTrainer -server -port 8080  → stellt die App im Netzwerk bereit (z. B. Proxmox)
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"
)

//go:embed index.html manifest.webmanifest sw.js icons
var webFiles embed.FS

const desktopPort = 47833 // fester Port, damit der Lernstand (localStorage) erhalten bleibt

var lastPing atomic.Int64

func main() {
	server := flag.Bool("server", false, "Server-Modus: im Netzwerk bereitstellen, kein Fenster öffnen")
	port := flag.Int("port", 8080, "Port im Server-Modus")
	addr := flag.String("addr", "0.0.0.0", "Adresse im Server-Modus")
	flag.Parse()

	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFiles, ".")
	files := http.FileServer(http.FS(sub))
	mux.HandleFunc("/__alive", func(w http.ResponseWriter, r *http.Request) {
		lastPing.Store(time.Now().Unix())
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch filepath.Ext(r.URL.Path) {
		case ".webmanifest":
			w.Header().Set("Content-Type", "application/manifest+json")
		case ".js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		}
		if r.URL.Path == "/" || r.URL.Path == "/index.html" || r.URL.Path == "/sw.js" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})

	if *server {
		listen := fmt.Sprintf("%s:%d", *addr, *port)
		log.Printf("TenseTrainer läuft auf http://%s  (beenden mit Strg+C)", listen)
		log.Fatal(http.ListenAndServe(listen, mux))
	}

	// Desktop-Modus
	url := fmt.Sprintf("http://127.0.0.1:%d/", desktopPort)
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", desktopPort))
	if err != nil {
		// läuft schon → nur ein weiteres Fenster öffnen
		openWindow(url)
		return
	}
	start := time.Now().Unix()
	go func() {
		for range time.Tick(10 * time.Second) {
			lp := lastPing.Load()
			now := time.Now().Unix()
			if (lp == 0 && now-start > 300) || (lp > 0 && now-lp > 180) {
				os.Exit(0) // Fenster wurde geschlossen
			}
		}
	}()
	go func() {
		time.Sleep(300 * time.Millisecond)
		openWindow(url)
	}()
	log.Fatal(http.Serve(ln, mux))
}

// openWindow öffnet die App möglichst als eigenes Fenster (Edge/Chrome im App-Modus),
// sonst im Standardbrowser.
func openWindow(url string) {
	app := "--app=" + url
	size := "--window-size=1300,880"
	try := func(name string, args ...string) bool {
		if _, err := os.Stat(name); err != nil {
			if _, err2 := exec.LookPath(name); err2 != nil {
				return false
			}
		}
		return exec.Command(name, args...).Start() == nil
	}
	switch runtime.GOOS {
	case "windows":
		for _, p := range []string{
			os.Getenv("ProgramFiles(x86)") + `\Microsoft\Edge\Application\msedge.exe`,
			os.Getenv("ProgramFiles") + `\Microsoft\Edge\Application\msedge.exe`,
			os.Getenv("ProgramFiles") + `\Google\Chrome\Application\chrome.exe`,
			os.Getenv("ProgramFiles(x86)") + `\Google\Chrome\Application\chrome.exe`,
			os.Getenv("LocalAppData") + `\Google\Chrome\Application\chrome.exe`,
		} {
			if try(p, app, size) {
				return
			}
		}
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		for _, p := range []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		} {
			if try(p, app, size) {
				return
			}
		}
		exec.Command("open", url).Start()
	default:
		for _, p := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge"} {
			if try(p, app, size) {
				return
			}
		}
		exec.Command("xdg-open", url).Start()
	}
}
