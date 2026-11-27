# English Grammatik Trainer (TenseTrainer)

Probleme mit englischer Grammatik? Dieses Tool hilft beim Lernen der englischen Zeitformen – mit Erklärungen, Beispielen, Übungen und einem Proben-Modus mit Schulnote.

Die App ist **eine einzige HTML-Datei** (`index.html`). Sie läuft in jedem modernen Browser, ohne Installation und ohne Server – auch offline.

## Starten

- **Lokal:** `index.html` herunterladen und doppelt anklicken.
- **Online über GitHub Pages:** im Repository unter *Settings → Pages* als Quelle den Branch `main` (Ordner `/`) wählen. Die App ist dann unter `https://dm5cq.github.io/English-Gramatik-Trainer/` erreichbar.

## Inhalte

Sechs Zeitformen, jeweils mit Erklärung, Bildung, Schreibregeln, Signalwörtern, Merksatz, Zeitstrahl und Beispielen mit deutscher Übersetzung (inkl. Vorlesefunktion):

- Simple Present
- Present Progressive
- Simple Past (mit Tabelle unregelmäßiger Verben)
- Past Progressive
- Future I (will)
- Going to Future

Dazu vier direkte Vergleiche: Simple Present ↔ Present Progressive, Simple Past ↔ Present Progressive, Simple Past ↔ Past Progressive, will ↔ going to.

## Übungen

Insgesamt rund **400 Aufgaben**:

| Übungsart | Umfang |
|---|---|
| Lückentext (Verb in richtige Form setzen) | ca. 125 |
| Multiple Choice | 72 |
| „Welche Zeitform?“ (Satz zuordnen) | 36 |
| Sätze bilden aus Stichwörtern | 165 (64 lange, 101 kurze) |

**Sätze bilden:** Aus Stichwörtern wie `last summer / fly / Australia / stay / three weeks` wird ein ganzer englischer Satz. Bei etwa jeder dritten Aufgabe fehlt der deutsche Satz – dann formuliert man selbst. Mehrere Lösungen sind erlaubt: Neben den hinterlegten Musterlösungen erkennt die App auch eigene Formulierungen (alle Wörter verwendet, richtige Zeitform, keine typischen Fehler wie *didn't went* oder *she always eat*). Für korrekte, aber ungewöhnliche Lösungen gibt es den Knopf „Meine Lösung war auch richtig“.

**Lernlogik:** Falsch beantwortete Aufgaben kommen bevorzugt wieder, danach noch nicht gesehene.

## Proben-Modus

Wie eine echte Schulprobe:

- gemischt aus allen Aufgabentypen oder nur „Sätze bilden“
- 10 bis 40 Aufgaben, optional mit Zeitlimit (10/15/20 Minuten)
- Rückmeldung erst nach dem Abgeben
- Note 1–6, Auswertung je Zeitform und Liste aller Aufgaben mit Lösungen

Notenschlüssel: ab 92 % → 1 · ab 81 % → 2 · ab 67 % → 3 · ab 50 % → 4 · ab 30 % → 5 · darunter 6

Auch jede normale Übungsrunde endet mit einer Note.

## Datenschutz

Lernstand und falsch beantwortete Aufgaben werden nur im eigenen Browser gespeichert (`localStorage`). Es werden keine Daten an einen Server geschickt. „Fortschritt zurücksetzen“ auf der Übersicht löscht alles.

## Lizenz

[PolyForm Noncommercial 1.0.0](LICENSE.md) – Nutzung, Weitergabe und Änderung sind für nicht-kommerzielle Zwecke erlaubt (z. B. privat, in der Schule, im Verein). Kommerzielle Nutzung ist nicht gestattet.

## Autor

Idee und Prompt: **Stefan J. Kaiser DM5CQ / OE8KKS**
Umsetzung: Claude (Anthropic), November 2026
