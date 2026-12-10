# English Grammatik Trainer (TenseTrainer)

Probleme mit englischer Grammatik? Dieses Tool hilft beim Lernen der englischen Zeitformen – mit Erklärungen, Beispielen, Übungen und einem Proben-Modus mit Schulnote.

Die App ist **eine einzige HTML-Datei** (`index.html`). Sie läuft als portable Windows-EXE, als Mac-App, als Webseite auf dem eigenen Server und als Web-App auf iPhone und iPad.

## Download – fertige Pakete (ZIP)

| Paket | Inhalt |
|---|---|
| [**TenseTrainer-Komplett.zip**](download/TenseTrainer-Komplett.zip) | alles zusammen: alle Pakete, Anleitung, Prompt-Export |
| [TenseTrainer-Windows.zip](download/TenseTrainer-Windows.zip) | portable EXE für Windows |
| [TenseTrainer-Mac.zip](download/TenseTrainer-Mac.zip) | App für macOS (Apple Silicon und Intel) |
| [TenseTrainer-iPhone-iPad.zip](download/TenseTrainer-iPhone-iPad.zip) | Web-App für iPhone und iPad (Home-Bildschirm) |
| [TenseTrainer-Proxmox-Server.zip](download/TenseTrainer-Proxmox-Server.zip) | Server-Version: Docker/Portainer, LXC-Dienst oder vorhandener Webserver |

Jedes Paket enthält eine `LIESMICH.txt` mit den Schritten, die Benutzeranleitung als PDF und die Lizenz.

## Starten – vier Wege

### 1. Windows: portable EXE
[`download/TenseTrainer-Windows.exe`](download/TenseTrainer-Windows.exe) herunterladen und doppelklicken – keine Installation nötig, läuft auch vom USB-Stick.
Die App öffnet sich in einem eigenen Fenster (Edge oder Chrome im App-Modus) und beendet sich von selbst, wenn das Fenster geschlossen wird. Der Lernstand bleibt gespeichert.

Beim ersten Start warnt Windows eventuell („Der Computer wurde durch Windows geschützt“), weil die EXE nicht signiert ist: **Weitere Informationen → Trotzdem ausführen**.

### 2. Mac
[`download/TenseTrainer-macOS.zip`](download/TenseTrainer-macOS.zip) entpacken und `TenseTrainer.app` in „Programme“ ziehen. Beim ersten Mal **Rechtsklick → Öffnen** (die App ist nicht von Apple signiert).

### 3. Als Webseite auf dem eigenen Server (z. B. Proxmox)

**Mit Docker / Portainer** (empfohlen):
- Portainer → *Stacks* → *Add stack* → *Repository*
- Repository-URL: `https://github.com/dm5cq/English-Gramatik-Trainer`, Compose-Pfad: `docker-compose.yml`
- *Deploy* – danach läuft die App unter `http://<IP-des-Docker-Hosts>:8088`

Oder auf der Kommandozeile:
```sh
git clone https://github.com/dm5cq/English-Gramatik-Trainer.git
cd English-Gramatik-Trainer
docker compose up -d --build
```

**Ohne Docker** (z. B. ein kleiner Debian-LXC):
```sh
mkdir -p /opt/tensetrainer
cp download/TenseTrainer-Linux-x64 /opt/tensetrainer/TenseTrainer   # bzw. -arm64
chmod +x /opt/tensetrainer/TenseTrainer
cp deploy/tensetrainer.service /etc/systemd/system/
systemctl enable --now tensetrainer
```
Die App läuft dann auf Port 8088. Für Windows gibt es zusätzlich `TenseTrainer-Server-Windows.exe -server -port 8088`.

### 4. iPhone und iPad (als Web-App)
TenseTrainer ist eine installierbare Web-App: Seite in **Safari** öffnen → **Teilen** → **„Zum Home-Bildschirm“**. Danach startet sie wie eine App im Vollbild.

- **Über GitHub Pages** (überall, auch offline): Im Repository unter *Settings → Pages* den Branch `main` und den Ordner `/ (root)` wählen. Adresse: `https://dm5cq.github.io/English-Gramatik-Trainer/`
- **Über den eigenen Server** (im Heimnetz): `http://<Server-IP>:8088` öffnen. Offline funktioniert die App nur über **HTTPS** – zum Beispiel mit Tailscale: `tailscale serve --bg 8088` auf dem Server, dann die angezeigte `https://…ts.net`-Adresse auf dem iPhone öffnen.

Hinweis: Der Lernstand wird auf jedem Gerät getrennt gespeichert.

### Einfach so
`index.html` herunterladen und im Browser öffnen funktioniert ebenfalls.

### Selbst bauen
Mit Go 1.22 oder neuer: `./build.sh` – baut alle Programme in den Ordner `download/`.

## Inhalte

Alle **13 englischen Zeitformen**, aufgeteilt in **Grundlagen** und **Aufbau**, jeweils mit Symbol, Farbe, Formel-Bausteinen, Leitfrage, Erklärung, Schreibregeln, Signalwörtern, Merksatz, Zeitstrahl und Beispielen mit deutscher Übersetzung. In den Beispielen sind die erkennbaren Verbteile farbig und die Endungen unterstrichen; alles lässt sich vorlesen (Englisch und Deutsch):

| | Gegenwart | Vergangenheit | Zukunft |
|---|---|---|---|
| **Grundlagen** | Simple Present · Present Progressive · Present Perfect | Simple Past · Past Progressive | Future I (will) · Going to Future |
| **Aufbau** | Present Perfect Progressive | Past Perfect · Past Perfect Progressive | Future Progressive · Future II (Future Perfect) · Future Perfect Progressive |

Zum Present Perfect, Past Perfect und Future II gibt es eine Tabelle der unregelmäßigen Verben in drei Formen.

Dazu acht direkte Vergleiche: Simple Present ↔ Present Progressive, Simple Past ↔ Present Progressive, Simple Past ↔ Past Progressive, Simple Past ↔ Present Perfect, Present Perfect ↔ Present Perfect Progressive, Simple Past ↔ Past Perfect, will ↔ going to, Future I ↔ Future II.

## Zeitformen auswählen

Damit man nicht durcheinanderkommt, wählt man per **Checkbox** aus, welche Zeitformen man gerade lernt – von einer einzigen bis zu allen 13 (auf der Übersicht oder unter „☑ Zeitformen auswählen“). Schnell-Knöpfe: Nur Grundlagen, Alle 13, Nur Gegenwart, Nur Vergangenheit, Nur Zukunft, Nur Aufbau. Nur die ausgewählten Zeitformen erscheinen im Menü, auf dem Zeitstrahl, in der Merkhilfe und in allen Übungen und Proben.

## Merkhilfe

- **Großer Zeitstrahl** mit allen 13 Zeitformen von der Vergangenheit in die Zukunft (auch auf der Startseite)
- **Entscheidungshilfe „Welche Zeitform passt?“** in zwei Schritten: Wann? → passende Leitfrage
- **Formel-Karten** für jede Zeitform mit Merkbild, Leitfrage, Beispiel und Signalwörtern
- **Unregelmäßige Verben** nach Merk-Mustern gruppiert (A–B–C, A–B–B, A–B–A)

## Hilfen bei Legasthenie

- **Lesehilfe** (oben rechts): leicht lesbare Schrift Lexend, drei Schriftgrößen, weite Abstände, dunkles oder helles Creme-Farbschema
- **Feste Farbe und Symbol** je Zeitform – überall in der App gleich
- **Vorlesen** von Beispielen, Lückensätzen und deutschen Sätzen
- **Zweite Chance:** Bei nur einem falschen Buchstaben (bzw. einem kleinen Fehler im Satz) gibt es einen Hinweis und einen zweiten Versuch
- **Fehler wiederholen:** sammelt alle noch nicht gelösten Aufgaben
- **Dein nächster Schritt:** Die Startseite schlägt die schwächste oder noch nicht geübte Zeitform vor – erst die Grundlagen, dann den Aufbau

## Übungen

Insgesamt **720 Aufgaben**:

| Übungsart | Umfang |
|---|---|
| Lückentext (Verb in richtige Form setzen) | 210 |
| Multiple Choice | 155 |
| „Welche Zeitform?“ (Satz zuordnen) | 69 |
| Signalwort → Zeitform | 51 |
| Sätze bilden aus Stichwörtern | 235 (92 lange, 143 kurze) |

Jede Zeitform hat eigene Reiter für Lückentext, Multiple Choice, Sätze bilden und einen **Test mit Note**.

**Sätze bilden:** Aus Stichwörtern wie `last summer / fly / Australia / stay / three weeks` wird ein ganzer englischer Satz. Bei etwa jeder dritten Aufgabe fehlt der deutsche Satz – dann formuliert man selbst. Mehrere Lösungen sind erlaubt: Neben den hinterlegten Musterlösungen erkennt die App auch eigene Formulierungen (alle Wörter verwendet, richtige Zeitform, keine typischen Fehler wie *didn't went* oder *she always eat*). Für korrekte, aber ungewöhnliche Lösungen gibt es den Knopf „Meine Lösung war auch richtig“.

**Lernlogik:** Falsch beantwortete Aufgaben kommen bevorzugt wieder, danach noch nicht gesehene.

## Proben-Modus

Wie eine echte Schulprobe:

- gemischt aus allen Aufgabentypen oder nur „Sätze bilden“
- frei wählbar, welche Zeitformen drankommen (oder schnell: alle, nur Grundlagen, nur Aufbau)
- 10 bis 40 Aufgaben, optional mit Zeitlimit (10/15/20 Minuten)
- Rückmeldung erst nach dem Abgeben
- Note 1–6, Auswertung je Zeitform und Liste aller Aufgaben mit Lösungen

Notenschlüssel: ab 92 % → 1 · ab 81 % → 2 · ab 67 % → 3 · ab 50 % → 4 · ab 30 % → 5 · darunter 6

Auch jede normale Übungsrunde endet mit einer Note.

## Datenschutz

Lernstand und falsch beantwortete Aufgaben werden nur im eigenen Browser gespeichert (`localStorage`). Es werden keine Daten an einen Server geschickt. „Fortschritt zurücksetzen“ auf der Übersicht löscht alles.

## Dokumente

- [Benutzeranleitung (PDF)](docs/Benutzeranleitung-TenseTrainer.pdf)
- [Prompt-Export](PROMPT.md) – alle Anweisungen, mit denen die App entstanden ist

## Lizenz

[PolyForm Noncommercial 1.0.0](LICENSE.md) – Nutzung, Weitergabe und Änderung sind für nicht-kommerzielle Zwecke erlaubt (z. B. privat, in der Schule, im Verein). Kommerzielle Nutzung ist nicht gestattet.

## Autor

© 2026 **Simon J. Kaiser** – Idee und Umsetzung

**Keine kommerzielle Nutzung!**
