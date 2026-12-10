# Prompt-Export – TenseTrainer

© 2026 Simon J. Kaiser – Idee und Umsetzung · **Keine kommerzielle Nutzung!**

Dieses Dokument enthält alle Anweisungen (Prompts), mit denen der TenseTrainer entstanden ist.
Teil 1 fasst alles in einem einzigen Prompt zusammen – damit lässt sich die App in einem Schritt neu erstellen.
Teil 2 enthält die Original-Prompts in der Reihenfolge, in der sie gestellt wurden.

---

## Teil 1 – Gesamt-Prompt (zusammengefasst)

> Erstelle eine webbasierte Übungs-App für englische Grammatik („TenseTrainer“) als **eine einzige HTML-Datei** im Stil einer dunklen Desktop-App (Titelleiste, Seitenleiste, Arbeitsbereich, Statusleiste).
>
> **Zeitformen:** alle 13 englischen Zeitformen, aufgeteilt in
> - *Grundlagen:* Simple Present, Present Progressive, Present Perfect, Simple Past, Past Progressive, Future I (will), Going to Future
> - *Aufbau:* Present Perfect Progressive, Past Perfect, Past Perfect Progressive, Future Progressive, Future II (Future Perfect), Future Perfect Progressive
>
> Jede Zeitform bekommt eine feste Farbe, ein Symbol und ein Merkbild, eine Formel als farbige Bausteine (z. B. `have/has` + `3. Form`), eine Leitfrage („Frag dich: …“), Verwendung, Bildung (bejaht, verneint, Frage), Regeln und Stolperfallen, Signalwörter, Merksatz, Lerntrick, einen kleinen Zeitstrahl und Beispiele mit deutscher Übersetzung. In den Beispielen ist der Verbteil farbig und die Endung (-s, -ing, -ed) unterstrichen. Zum Simple Past, Present Perfect, Past Perfect und Future II gehört eine Tabelle der unregelmäßigen Verben in drei Formen, nach Mustern gruppiert.
>
> **Grafische Merkhilfe:** ein großer Zeitstrahl mit allen Zeitformen von der Vergangenheit in die Zukunft (anklickbar), eine Entscheidungshilfe „Welche Zeitform passt?“ in zwei Schritten (Wann? → Leitfrage), Formel-Karten und Lerntipps. Dazu Vergleiche: Simple Present ↔ Present Progressive, Simple Past ↔ Present Progressive, Simple Past ↔ Past Progressive, Simple Past ↔ Present Perfect, Present Perfect ↔ Present Perfect Progressive, Simple Past ↔ Past Perfect, will ↔ going to, Future I ↔ Future II. Wichtige Inhalte aus meinen Vorgaben: Simple Present wird häufiger benutzt als Present Progressive; für abgeschlossene Handlungen ist das Simple Past die Standardform; Lerntrick: Wenn man auf Deutsch „gerade“ sagen kann, braucht man oft das Present Progressive.
>
> **Übungen (deutlich über 100 Aufgaben, damit ein klarer Lerneffekt entsteht):** Lückentext, Multiple Choice, „Welche Zeitform?“ (Satz oder Signalwort zuordnen), **Sätze bilden** aus Stichwörtern (z. B. `flight / long / very` → *The flight was very long.*) mit kurzen und längeren Sätzen. Bei etwa jeder dritten Satzaufgabe fehlt per Zufall der deutsche Satz. Mehrere Lösungen sind erlaubt: Musterlösungen in Varianten, außerdem werden eigene Formulierungen erkannt (alle Wörter verwendet, richtige Zeitform, keine typischen Fehler). Jede Zeitform hat Lückentext, Multiple Choice, Sätze bilden und einen Test. Falsch beantwortete Aufgaben kommen bevorzugt wieder; „Fehler wiederholen“ sammelt sie. Jede Übungsrunde endet mit einer **Schulnote**.
>
> **Proben-Modus:** wie eine Schulprobe, alle Zeitformen gemischt (oder ausgewählt, oder nur „Sätze bilden“), 10–40 Aufgaben, optional mit Zeitlimit, Rückmeldung erst nach dem Abgeben, Note 1–6 (ab 92 % → 1, ab 81 % → 2, ab 67 % → 3, ab 50 % → 4, ab 30 % → 5), Auswertung je Zeitform, Liste aller Aufgaben mit Lösung.
>
> **Hilfen bei Legasthenie** (Grammatik ist für mich dadurch schwer zu verstehen – die App soll meinen Lernfortschritt beschleunigen): Lesehilfe mit leicht lesbarer Schrift (Lexend), drei Schriftgrößen, weite Abstände, dunkles oder helles Creme-Farbschema; Vorlesen auf Englisch und Deutsch; „Zweite Chance“ bei nur einem falschen Buchstaben; Vorschlag „Dein nächster Schritt“ (erst Grundlagen, dann Aufbau).
>
> **Betrieb:** als portable Windows-EXE (eigenes Fenster), als Mac-App, als Webseite auf meinem Proxmox-Server (Docker/Portainer oder als Dienst in einem LXC) und als installierbare Web-App für iPhone und iPad (Home-Bildschirm, offline).
>
> **Copyright:** © 2026 Simon J. Kaiser – Idee und Umsetzung. Keine kommerzielle Nutzung! Lizenz: PolyForm Noncommercial 1.0.0. Veröffentlichung auf GitHub (dm5cq/English-Gramatik-Trainer) mit README, Benutzeranleitung als PDF und diesem Prompt-Export.

---

## Teil 2 – Original-Prompts (chronologisch)

### 1. Grundidee
> erstelle mir eine übungs App Webbasiert für Englisch zum Beispiel sollte es für die Zeitformen Simple present, present progressive, simple past, past progressive, Future I und Going to Future Beispiele, Erklärungen und übungen enthalten Im Englischen wird Simple Past deutlich häufiger verwendet als Present Progressive, wenn man über abgeschlossene Handlungen in der Vergangenheit spricht.
>
> 1. Simple Past (Vergangenheit, abgeschlossen)
>
> Verwendung:
>
> Etwas ist passiert und beendet.
> Oft mit Zeitangaben wie yesterday, last week, two days ago.
>
> Beispiele:
>
> I played football yesterday. → Ich spielte gestern Fußball.
> She visited her grandmother last weekend. → Sie besuchte ihre Großmutter letztes Wochenende.
> We watched a movie last night. → Wir haben gestern Abend einen Film geschaut.
> 2. Present Progressive (gerade jetzt)
>
> Verwendung:
>
> Eine Handlung passiert im Moment des Sprechens.
> Signalwörter: now, at the moment, right now.
>
> Bildung: am/is/are + Verb + ing
>
> Beispiele:
>
> I am doing my homework now. → Ich mache gerade meine Hausaufgaben.
> She is reading a book at the moment. → Sie liest gerade ein Buch.
> They are playing football now. → Sie spielen gerade Fußball.
> Vergleich
> Simple Past	Present Progressive
> I played football yesterday.	I am playing football now.
> She watched TV last night.	She is watching TV now.
> We ate pizza on Friday.	We are eating pizza now.
>
> Merksatz:
>
> Simple Past = etwas ist schon passiert und vorbei.
> Present Progressive = etwas passiert gerade jetzt.
>
> Kleiner Lerntrick: Wenn du auf Deutsch „gerade“ sagen kannst, brauchst du oft das Present Progressive. Wenn die Handlung abgeschlossen ist, nimmst du meistens das Simple Past. 😊
>
> was nutz man häufiger simple present oder present progressive - und gib mir dann beispiele
>
> Zwischen Simple Present und Present Progressive benutzt man im Englischen Simple Present häufiger.
>
> Simple Present
>
> Verwendet man für:
>
> Gewohnheiten
> regelmäßige Handlungen
> Fakten
> Hobbys
>
> Beispiele:
>
> I play football every Saturday. → Ich spiele jeden Samstag Fußball.
> She goes to school every day. → Sie geht jeden Tag zur Schule.
> We live in Germany. → Wir leben in Deutschland.
> The sun rises in the east. → Die Sonne geht im Osten auf.
> Present Progressive
>
> Verwendet man für:
>
> Handlungen, die gerade jetzt passieren
> vorübergehende Situationen
>
> Beispiele:
>
> I am playing football now. → Ich spiele gerade Fußball.
> She is doing her homework at the moment. → Sie macht gerade ihre Hausaufgaben.
> We are watching a film right now. → Wir schauen gerade einen Film.
> Direkter Vergleich
>
> I play football every Saturday. ✅ (regelmäßig)
>
> I am playing football now. ✅ (gerade jetzt)
>
> She reads books every evening. ✅
>
> She is reading a book right now. ✅
>
> They go to school every day. ✅
>
> They are going to school now. ✅
>
> Merksatz
>
> Simple Present = immer, oft, regelmäßig
> Present Progressive = gerade jetzt
>
> Typische Signalwörter:
>
> Simple Present:
>
> always
> often
> usually
> sometimes
> every day/week/year
>
> Present Progressive:
>
> now
> right now
> at the moment
> currently
>
> 👉 In Schulaufgaben ist Simple Present meistens die Standardform. Nur wenn etwas gerade passiert, nimmst du Present Progressive. 😊 und bitte leg los! das Layout bitte im Siel der Bilderrahmen App

### 2. Proben-Modus
> ergänze einen proben mode - in dem alle Zeitformen durcheinander gemischt kommen

### 3. Mehr Aufgaben
> der proben und übungsmode muss etwa über 100 verschiedene Fragen und Aufgaben enthalten damit diese einen klaren Lerneffekt haben.

### 4. Sätze bilden
> bau mir übungen in die appp ein woraus ich im probe modus aus wörtern komplette Sätze bilden muss - unter anwendung der verschienenen Zeitformen - stell mir viele Wörter zusammen - damit es viele unterschiedliche möglichkeiten gibt. hier ein paar beispiele - diese übung soll als probe einzeln auch nur mit diesen möglich sein 1. flight / long / very
> (Der Flug war sehr lang.)
> 2. Sydney / arrived / yesterday
> (Ich bin gestern in Sydney angekommen.)
> 3. weather / hot / sunny
> (Das Wetter ist heiß und sonnig.)
> 4. saw / kangaroos / first / time
> (Ich habe zum ersten Mal Kängurus gesehen.)
> 5. tomorrow / going / beach
> (Morgen gehe ich an den Strand.)
> 6. food / delicious / expensive
> (Das Essen ist lecker, aber teuer.)
> 7. wish / here
> (Ich wünschte, du wärst hier.)

### 5. Längere Sätze, mehrere Lösungen, Noten
> Bitte mach längere Sätze - lass per Zufall auch mal die Deutschen Sätze weg, es sollen mehere Lösungen zu gelassen werden. Am Ende soll es auch ein Notenbewertung geben.

### 6. Veröffentlichung auf GitHub
> veröffentliche es auf dem Github dm5cq/English-Gramatik-Trainer: Probleme mit Englisher Gramatik - das Tool kann beim lernen helfen.

### 7. Present Perfect, Zeitstrahl, Hilfe bei Legasthenie
> ergänze die Zeitform present perfect und mach einen Zeitstrhal auch als Grafik mit allen Zeitformen von der Vergangenheit in die Zukunft - ergänze entsprechende übeungen und Tests für alle Zeitformen. Mach mir eine Grafische Darstellung damit ich mir das gut merken kann. Mein Thema ist das Gramatik als Legastheniker schwer zu verstehen ist. Hilf mir dabei das die App und die Darstellung meinen Lernvortschritt beschläunigt.

### 8. Alle Zeitformen
> hier fehlt aber noch Future II - als alles was es an Zeitformen im english gibt. bau dass noch mit ein

### 9. EXE, Server und iPhone/iPad
> kannst DU es noch so erweitern dass die App als portable EXE läuft und auch als Webseite auf meinem proxmox Server läuft - oder dass ich sie auf meinem iphone oder ipad auch laufen lassen kann und damit lernekk kann

### 10. Copyright, Prompt-Export, Benutzeranleitung
> ergänze noch einen Copyright hinweis - Idee und Umsetzung Simon J. Kaiser, keine kommerzielle Nutzung ! exportiere den promt - erstelle eine Benuteranleitung als pdf push es auf Github
