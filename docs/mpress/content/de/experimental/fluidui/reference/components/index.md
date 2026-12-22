---
title: "Komponenten"
description: "Alle FluidUI-Komponenten mit Bild, Beispiel und API."
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

Alle Komponenten befinden sich im Paket `github.com/wailsapp/wails/v3/pkg/fluidui` und sehen in
jedem Skin korrekt aus. Jede Seite zeigt eine laufende Komponente, den zugehörigen Go-Code und ihre API. Um alle
auf einmal zu sehen, erstelle die [Komponentengalerie](/experimental/fluidui/components/).

## Aktionen

@cards{cols="3"}
[Schaltfläche](/experimental/fluidui/reference/components/button/)
![Sieben Schaltflächen: Standard, Sekundär, Kontur, Transparent, Destruktiv, ein als farbiger Text dargestellter Link und eine abgeblendete deaktivierte Schaltfläche; darunter eine Reihe von Schaltflächen mit Symbolen und eine Zeile mit der Anzahl der Betätigungen einer Schaltfläche](/assets/fluidui/reference/button-dark.webp?theme=dark)
![Sieben Schaltflächen: Standard, Sekundär, Kontur, Transparent, Destruktiv, ein als farbiger Text dargestellter Link und eine abgeblendete deaktivierte Schaltfläche; darunter eine Reihe von Schaltflächen mit Symbolen und eine Zeile mit der Anzahl der Betätigungen einer Schaltfläche](/assets/fluidui/reference/button-light.webp?theme=light)
---
[Schaltflächengruppe](/experimental/fluidui/reference/components/button-group/)
![Eine verbundene Reihe aus drei sekundären Schaltflächen „Liste“, „Raster“ und „Board“ mit dünnen Trennlinien, eine zweite verbundene Gruppe mit der Beschriftung „Zoom“ und zwei reinen Symbolschaltflächen sowie eine Zeile mit der Aufforderung „Layout auswählen“](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![Eine verbundene Reihe aus drei sekundären Schaltflächen „Liste“, „Raster“ und „Board“ mit dünnen Trennlinien, eine zweite verbundene Gruppe mit der Beschriftung „Zoom“ und zwei reinen Symbolschaltflächen sowie eine Zeile mit der Aufforderung „Layout auswählen“](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[Umschaltfläche](/experimental/fluidui/reference/components/toggle/)
![Drei konturierte Umschaltflächen in einer Reihe: „Fett“, „Kursiv“ (aktiviert) und eine reine Symbolschaltfläche für „Unterstrichen“; darunter die Zeile „Fett ist deaktiviert“](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![Drei konturierte Umschaltflächen in einer Reihe: „Fett“, „Kursiv“ (aktiviert) und eine reine Symbolschaltfläche für „Unterstrichen“; darunter die Zeile „Fett ist deaktiviert“](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[Umschaltflächengruppe](/experimental/fluidui/reference/components/toggle-group/)
![Eine verbundene Reihe aus drei konturierten Umschaltflächen mit Symbolen: „Links“ (aktiviert und farbig hervorgehoben), „Zentriert“ und „Rechts“; darunter die Zeile „Ausrichtung: links“ und eine zweite Reihe mit „Fett“, „Kursiv“ und „Unterstrichen“, wobei „Fett“ und „Kursiv“ aktiviert sind](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![Eine verbundene Reihe aus drei konturierten Umschaltflächen mit Symbolen: „Links“ (aktiviert und farbig hervorgehoben), „Zentriert“ und „Rechts“; darunter die Zeile „Ausrichtung: links“ und eine zweite Reihe mit „Fett“, „Kursiv“ und „Unterstrichen“, wobei „Fett“ und „Kursiv“ aktiviert sind](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[Zum Bestätigen gedrückt halten](/experimental/fluidui/reference/components/hold-to-confirm/)
![Eine rote Schaltfläche „Projekt löschen“ über der Zeile „Zum Löschen gedrückt halten“](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![Eine rote Schaltfläche „Projekt löschen“ über der Zeile „Zum Löschen gedrückt halten“](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## Formulare

@cards{cols="3"}
[Eingabefeld](/experimental/fluidui/reference/components/input/)
![Ein mit „Ihr Name“ beschriftetes Texteingabefeld mit dem Platzhalter „Ada Lovelace“, darunter eine Begrüßungszeile sowie ein mit „E-Mail“ beschriftetes Eingabefeld, das „ada@example“ enthält und wegen einer ungültigen Eingabe rot umrandet ist](/assets/fluidui/reference/input-dark.webp?theme=dark)
![Ein mit „Ihr Name“ beschriftetes Texteingabefeld mit dem Platzhalter „Ada Lovelace“, darunter eine Begrüßungszeile sowie ein mit „E-Mail“ beschriftetes Eingabefeld, das „ada@example“ enthält und wegen einer ungültigen Eingabe rot umrandet ist](/assets/fluidui/reference/input-light.webp?theme=light)
---
[Beschriftung](/experimental/fluidui/reference/components/label/)
![Die Beschriftung „E-Mail-Adresse“ über einem leeren Texteingabefeld mit dem Platzhalter „name@example.com“](/assets/fluidui/reference/label-dark.webp?theme=dark)
![Die Beschriftung „E-Mail-Adresse“ über einem leeren Texteingabefeld mit dem Platzhalter „name@example.com“](/assets/fluidui/reference/label-light.webp?theme=light)
---
[Formularfeld](/experimental/fluidui/reference/components/field/)
![Drei Felder: „E-Mail“ mit Pflichtfeld-Sternchen, Eingabefeld und darunterstehender Beschreibung; „Benutzername“ mit einem rot umrandeten Eingabefeld und einer roten Meldung darunter; sowie „Benachrichtigungen“ mit einem Schalter neben der Beschriftung](/assets/fluidui/reference/field-dark.webp?theme=dark)
![Drei Felder: „E-Mail“ mit Pflichtfeld-Sternchen, Eingabefeld und darunterstehender Beschreibung; „Benutzername“ mit einem rot umrandeten Eingabefeld und einer roten Meldung darunter; sowie „Benachrichtigungen“ mit einem Schalter neben der Beschriftung](/assets/fluidui/reference/field-light.webp?theme=light)
---
[Mehrzeiliges Textfeld](/experimental/fluidui/reference/components/textarea/)
![Ein mit „Nachricht“ beschriftetes mehrzeiliges Textfeld mit Platzhaltertext und Ziehgriff zur Größenänderung; darunter eine Zeile mit der Angabe 0 Zeichen](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![Ein mit „Nachricht“ beschriftetes mehrzeiliges Textfeld mit Platzhaltertext und Ziehgriff zur Größenänderung; darunter eine Zeile mit der Angabe 0 Zeichen](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[Eingabegruppe](/experimental/fluidui/reference/components/input-group/)
![Ein zusammenhängendes Steuerelement mit dem Text https:// links, einem Eingabefeld mit dem Platzhalter example.com und einer Go-Schaltfläche rechts, über der Zeile Adresse eingeben](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![Ein zusammenhängendes Steuerelement mit dem Text https:// links, einem Eingabefeld mit dem Platzhalter example.com und einer Go-Schaltfläche rechts, über der Zeile Adresse eingeben](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[Zahleneingabe](/experimental/fluidui/reference/components/number-input/)
![Zwei Zahleneingabefelder: Das erste zeigt 240 mit einem Einheiten-Auswahlmenü für px, das zweite 0.3 mit dem Suffix s; darüber die Zeile „Breite: 240px“](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![Zwei Zahleneingabefelder: Das erste zeigt 240 mit einem Einheiten-Auswahlmenü für px, das zweite 0.3 mit dem Suffix s; darüber die Zeile „Breite: 240px“](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[Suchfeld](/experimental/fluidui/reference/components/search-field/)
![Ein Suchfeld mit Lupensymbol, dem Platzhalter „Datei suchen“ und Pfeilsymbolen für „Zurück“ und „Weiter“ auf der rechten Seite; darüber eine Statuszeile mit 5 Dateien](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![Ein Suchfeld mit Lupensymbol, dem Platzhalter „Datei suchen“ und Pfeilsymbolen für „Zurück“ und „Weiter“ auf der rechten Seite; darüber eine Statuszeile mit 5 Dateien](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[Einmalcode-Eingabe](/experimental/fluidui/reference/components/input-otp/)
![Sechs Codefelder in zwei Dreiergruppen, wobei die ersten drei 4, 2 und 8 enthalten; darüber die Zeile „Sechsstelligen Code eingeben“](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![Sechs Codefelder in zwei Dreiergruppen, wobei die ersten drei 4, 2 und 8 enthalten; darüber die Zeile „Sechsstelligen Code eingeben“](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[Tag-Eingabe](/experimental/fluidui/reference/components/tag-input/)
![Ein Feld „Themen“ mit einer Beschreibung unter der Beschriftung und den drei Tags „go“, „gpu“ und „desktop“, die jeweils eine Schaltfläche zum Entfernen besitzen; darauf folgt ein leeres Feld zum Hinzufügen eines weiteren Tags](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![Ein Feld „Themen“ mit einer Beschreibung unter der Beschriftung und den drei Tags „go“, „gpu“ und „desktop“, die jeweils eine Schaltfläche zum Entfernen besitzen; darauf folgt ein leeres Feld zum Hinzufügen eines weiteren Tags](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[Kontrollkästchen](/experimental/fluidui/reference/components/checkbox/)
![Drei beschriftete Kontrollkästchen: „Geschäftsbedingungen akzeptieren“ ist nicht aktiviert, „Produktneuigkeiten zusenden“ ist aktiviert und „Alle auswählen“ zeigt als unbestimmten Zustand einen Strich; darüber befindet sich eine abgeblendete Schaltfläche „Weiter“](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![Drei beschriftete Kontrollkästchen: „Geschäftsbedingungen akzeptieren“ ist nicht aktiviert, „Produktneuigkeiten zusenden“ ist aktiviert und „Alle auswählen“ zeigt als unbestimmten Zustand einen Strich; darüber befindet sich eine abgeblendete Schaltfläche „Weiter“](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[Schalter](/experimental/fluidui/reference/components/switch/)
![Ein ausgeschalteter Schalter mit der Beschriftung „Flugmodus“, die Zeile „Flugmodus ist ausgeschaltet“ und ein zweiter, eingeschalteter Schalter mit der Beschriftung „WLAN“](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![Ein ausgeschalteter Schalter mit der Beschriftung „Flugmodus“, die Zeile „Flugmodus ist ausgeschaltet“ und ein zweiter, eingeschalteter Schalter mit der Beschriftung „WLAN“](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[Optionsgruppe](/experimental/fluidui/reference/components/radio-group/)
![Vier Optionen: „Starter“ (ausgewählt), „Pro“, „Team“ und das abgeblendete „Enterprise“; darüber die Zeile „Tarif: Starter“](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![Vier Optionen: „Starter“ (ausgewählt), „Pro“, „Team“ und das abgeblendete „Enterprise“; darüber die Zeile „Tarif: Starter“](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[Auswahlliste](/experimental/fluidui/reference/components/select/)
![Eine Auswahlliste, die „Banane“ anzeigt und deren darunterliegendes Popup geöffnet ist; es enthält „Apfel“, „Banane“ (markiert), „Kirsche“ und „Weintraube“](/assets/fluidui/reference/select-dark.webp?theme=dark)
![Eine Auswahlliste, die „Banane“ anzeigt und deren darunterliegendes Popup geöffnet ist; es enthält „Apfel“, „Banane“ (markiert), „Kirsche“ und „Weintraube“](/assets/fluidui/reference/select-light.webp?theme=light)
---
[Native Auswahlliste](/experimental/fluidui/reference/components/native-select/)
![Ein Auswahlfeld mit dem Platzhalter „Sprache auswählen“ und einem Pfeilsymbol; darüber die Zeile „Sprache auswählen“](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![Ein Auswahlfeld mit dem Platzhalter „Sprache auswählen“ und einem Pfeilsymbol; darüber die Zeile „Sprache auswählen“](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[Kombinationsfeld](/experimental/fluidui/reference/components/combobox/)
![Ein Kombinationsfeld mit dem Platzhalter „Framework suchen“ und darunter geöffneter Liste, die Wails, Gio, Ebitengine und Fyne enthält](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![Ein Kombinationsfeld mit dem Platzhalter „Framework suchen“ und darunter geöffneter Liste, die Wails, Gio, Ebitengine und Fyne enthält](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[Schieberegler](/experimental/fluidui/reference/components/slider/)
![Zwei horizontale Schieberegler: Der erste steht bei 40 von 100, darunter steht „Lautstärke: 40“; der zweite steht etwas unterhalb des ersten Drittels seiner Spur](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![Zwei horizontale Schieberegler: Der erste steht bei 40 von 100, darunter steht „Lautstärke: 40“; der zweite steht etwas unterhalb des ersten Drittels seiner Spur](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[Drehregler](/experimental/fluidui/reference/components/dial/)
![Ein runder, auf die Mitte eingestellter Drehregler neben dem Text „Pinselgröße: 50“](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![Ein runder, auf die Mitte eingestellter Drehregler neben dem Text „Pinselgröße: 50“](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[Datumsauswahl](/experimental/fluidui/reference/components/date-picker/)
![Eine Schaltfläche mit der Aufschrift „Fälligkeitsdatum auswählen“ und einem darunter geöffneten Kalender-Pop-up für Oktober 2026, über der Zeile „Kein Datum ausgewählt“](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![Eine Schaltfläche mit der Aufschrift „Fälligkeitsdatum auswählen“ und einem darunter geöffneten Kalender-Pop-up für Oktober 2026, über der Zeile „Kein Datum ausgewählt“](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[Kalender](/experimental/fluidui/reference/components/calendar/)
![Ein Kalender für Oktober 2026 mit Dropdown-Menüs für Monat und Jahr sowie den als Bereich hervorgehobenen Tagen 12 bis 16, über der Zeile „Zeitraum auswählen“](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![Ein Kalender für Oktober 2026 mit Dropdown-Menüs für Monat und Jahr sowie den als Bereich hervorgehobenen Tagen 12 bis 16, über der Zeile „Zeitraum auswählen“](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[Zeitauswahl](/experimental/fluidui/reference/components/time-picker/)
![Ein Zeitfeld mit der Anzeige 07:30 über der Zeile „Wecker um 07:30“](/assets/fluidui/reference/time-picker-dark.webp?theme=dark)
![Ein Zeitfeld mit der Anzeige 07:30 über der Zeile „Wecker um 07:30“](/assets/fluidui/reference/time-picker-light.webp?theme=light)
---
[Farbauswahl](/experimental/fluidui/reference/components/color-picker/)
![Eine Farbauswahl mit einem violetten Sättigungsquadrat, einem Farbtonregler und einem Hexadezimalfeld mit dem Wert 7C3AED, über der Zeile „Akzentfarbe #7C3AED“](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![Eine Farbauswahl mit einem violetten Sättigungsquadrat, einem Farbtonregler und einem Hexadezimalfeld mit dem Wert 7C3AED, über der Zeile „Akzentfarbe #7C3AED“](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## Anzeige

@cards{cols="3"}
[Text](/experimental/fluidui/reference/components/text/)
![Drei Textzeilen: ein einfacher Satz, eine größere fette Zeile und eine lange, mit Auslassungspunkten gekürzte Zeile](/assets/fluidui/reference/text-dark.webp?theme=dark)
![Drei Textzeilen: ein einfacher Satz, eine größere fette Zeile und eine lange, mit Auslassungspunkten gekürzte Zeile](/assets/fluidui/reference/text-light.webp?theme=light)
---
[Typografie](/experimental/fluidui/reference/components/typography/)
![Von groß nach klein: eine große Überschrift, eine kleinere Abschnittsüberschrift, ein Einleitungsabsatz, Fließtext, ein eingerücktes Zitat und ein dezent dargestellter Hinweis](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![Von groß nach klein: eine große Überschrift, eine kleinere Abschnittsüberschrift, ein Einleitungsabsatz, Fließtext, ein eingerücktes Zitat und ein dezent dargestellter Hinweis](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[Badge](/experimental/fluidui/reference/components/badge/)
![Eine Reihe mit vier Badges – „Standard“, „Sekundär“, „Kontur“ und „Destruktiv“ – über einer Reihe mit drei farblich abgestimmten Badges: „Ausgeliefert“ in Grün, „In Prüfung“ in Bernstein und „Beta“ in Violett](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![Eine Reihe mit vier Badges – „Standard“, „Sekundär“, „Kontur“ und „Destruktiv“ – über einer Reihe mit drei farblich abgestimmten Badges: „Ausgeliefert“ in Grün, „In Prüfung“ in Bernstein und „Beta“ in Violett](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[Avatar](/experimental/fluidui/reference/components/avatar/)
![Drei zunehmend größere runde Avatare mit den Initialen MK, AL und JR](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![Drei zunehmend größere runde Avatare mit den Initialen MK, AL und JR](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[Avatargruppe](/experimental/fluidui/reference/components/avatar-group/)
![Ein überlappender Stapel aus vier Kreisen, drei mit Initialen und ein vierter mit der Aufschrift +3, über einer Reihe aus drei separaten größeren Avataren](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![Ein überlappender Stapel aus vier Kreisen, drei mit Initialen und ein vierter mit der Aufschrift +3, über einer Reihe aus drei separaten größeren Avataren](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[Tastaturtaste](/experimental/fluidui/reference/components/kbd/)
![Zwei Textzeilen mit jeweils nachfolgenden Tastenkappen: „Speichern“ mit Strg und S sowie „Befehlspalette“ mit den Tasten Befehl, Umschalt und P](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![Zwei Textzeilen mit jeweils nachfolgenden Tastenkappen: „Speichern“ mit Strg und S sowie „Befehlspalette“ mit den Tasten Befehl, Umschalt und P](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[Symbol](/experimental/fluidui/reference/components/icon/)
![Vier Symbole in einer Reihe: eine Lupe, ein rotes Herz, ein Zahnrad mit dünnen Linien und ein größerer Stern](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![Vier Symbole in einer Reihe: eine Lupe, ein rotes Herz, ein Zahnrad mit dünnen Linien und ein größerer Stern](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[Bild](/experimental/fluidui/reference/components/image/)
![Ein Bild mit einem blau-violett-petrolfarbenen Farbverlauf, zweimal mit abgerundeten Ecken dargestellt: einmal als breites 16:9-Rechteck und einmal als Quadrat, beide zum Ausfüllen zugeschnitten; daneben eine SVG-Grafik mit einem violetten Kreis und einem weißen Häkchen](/assets/fluidui/reference/image-dark.webp?theme=dark)
![Ein Bild mit einem blau-violett-petrolfarbenen Farbverlauf, zweimal mit abgerundeten Ecken dargestellt: einmal als breites 16:9-Rechteck und einmal als Quadrat, beide zum Ausfüllen zugeschnitten; daneben eine SVG-Grafik mit einem violetten Kreis und einem weißen Häkchen](/assets/fluidui/reference/image-light.webp?theme=light)
---
[Benutzerdefiniertes Zeichnen](/experimental/fluidui/reference/components/custom/)
![Drei beschriftete Balken: Speicherplatz, 72 % belegt, Arbeitsspeicher, 35 % belegt, und Akku, 90 % verbleibend. Jeder Balken besteht aus einer abgerundeten grauen Spur, die entsprechend dem jeweiligen Anteil mit der Akzentfarbe gefüllt ist.](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![Drei beschriftete Balken: Speicherplatz, 72 % belegt, Arbeitsspeicher, 35 % belegt, und Akku, 90 % verbleibend. Jeder Balken besteht aus einer abgerundeten grauen Spur, die entsprechend dem jeweiligen Anteil mit der Akzentfarbe gefüllt ist.](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[Trennlinie](/experimental/fluidui/reference/components/separator/)
![Eine Überschrift mit Unterzeile, eine horizontale Linie und darunter die drei durch kurze vertikale Linien getrennten Links „Dokumentation“, „Quellcode“ und „Blog“](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![Eine Überschrift mit Unterzeile, eine horizontale Linie und darunter die drei durch kurze vertikale Linien getrennten Links „Dokumentation“, „Quellcode“ und „Blog“](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[Skelettansicht](/experimental/fluidui/reference/components/skeleton/)
![Ein grauer Kreis mit zwei unterschiedlich langen grauen Balken daneben, als Platzhalter für einen Avatar mit Titel und Untertitel](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![Ein grauer Kreis mit zwei unterschiedlich langen grauen Balken daneben, als Platzhalter für einen Avatar mit Titel und Untertitel](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[Ladeindikator](/experimental/fluidui/reference/components/spinner/)
![Ein kleiner Ladeindikator neben dem Text „Ihre Bibliothek wird synchronisiert“](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![Ein kleiner Ladeindikator neben dem Text „Ihre Bibliothek wird synchronisiert“](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[Fortschritt](/experimental/fluidui/reference/components/progress/)
![Zwei Fortschrittsbalken mit Beschriftungen: „Fotos werden hochgeladen: 60 Prozent“, teilweise gefüllt, und „Sicherung abgeschlossen“, vollständig gefüllt](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![Zwei Fortschrittsbalken mit Beschriftungen: „Fotos werden hochgeladen: 60 Prozent“, teilweise gefüllt, und „Sicherung abgeschlossen“, vollständig gefüllt](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[Statuspunkt](/experimental/fluidui/reference/components/status-dot/)
![Vier Zeilen mit jeweils einem farbigen Punkt und einer Beschriftung: ein bernsteinfarbener Punkt für „Build läuft“, Grün für „Tests bestanden“, Rot für „Bereitstellung fehlgeschlagen“ und Grau für „Agent offline“](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![Vier Zeilen mit jeweils einem farbigen Punkt und einer Beschriftung: ein bernsteinfarbener Punkt für „Build läuft“, Grün für „Tests bestanden“, Rot für „Bereitstellung fehlgeschlagen“ und Grau für „Agent offline“](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[Hinweis](/experimental/fluidui/reference/components/alert/)
![Zwei umrandete Banner: „Änderungen gespeichert“ mit einer Beschreibung und „Verbindung konnte nicht hergestellt werden“ im roten destruktiven Stil](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![Zwei umrandete Banner: „Änderungen gespeichert“ mit einer Beschreibung und „Verbindung konnte nicht hergestellt werden“ im roten destruktiven Stil](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[Benachrichtigung](/experimental/fluidui/reference/components/notification/)
![Drei übereinander angeordnete Benachrichtigungskarten: „Update bereit“ als Information, „Upload abgeschlossen“ als Erfolgsmeldung und „Speicher fast voll“ als Warnung, jeweils mit einem Symbol und einer Schaltfläche zum Schließen](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![Drei übereinander angeordnete Benachrichtigungskarten: „Update bereit“ als Information, „Upload abgeschlossen“ als Erfolgsmeldung und „Speicher fast voll“ als Warnung, jeweils mit einem Symbol und einer Schaltfläche zum Schließen](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[Leerzustand](/experimental/fluidui/reference/components/empty/)
![Zentriert angeordnet: ein Ordnersymbol über dem Titel „Noch keine Projekte“, eine Beschreibungszeile und eine Schaltfläche „Projekt erstellen“](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![Zentriert angeordnet: ein Ordnersymbol über dem Titel „Noch keine Projekte“, eine Beschreibungszeile und eine Schaltfläche „Projekt erstellen“](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[Karte](/experimental/fluidui/reference/components/card/)
![Eine Karte mit dem Titel „Teamtarif“ und einem rechts daneben angeordneten Badge „Beliebt“, einer Beschreibung, einem Preis, einer Zeile zu den Plätzen und einer Schaltfläche „Tarif auswählen“](/assets/fluidui/reference/card-dark.webp?theme=dark)
![Eine Karte mit dem Titel „Teamtarif“ und einem rechts daneben angeordneten Badge „Beliebt“, einer Beschreibung, einem Preis, einer Zeile zu den Plätzen und einer Schaltfläche „Tarif auswählen“](/assets/fluidui/reference/card-light.webp?theme=light)
---
[Listenelement](/experimental/fluidui/reference/components/item/)
![Zwei Listenzeilen: Dokumentation mit Symbol und Umrandung sowie Versionshinweise ohne Symbol und Umrandung](/assets/fluidui/reference/item-dark.webp?theme=dark)
![Zwei Listenzeilen: Dokumentation mit Symbol und Umrandung sowie Versionshinweise ohne Symbol und Umrandung](/assets/fluidui/reference/item-light.webp?theme=light)
---
[Seitenverhältnis](/experimental/fluidui/reference/components/aspect-ratio/)
![Eine Karte mit dem Text 16 : 9, die im Verhältnis 16 zu 9 breiter als hoch ist](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![Eine Karte mit dem Text 16 : 9, die im Verhältnis 16 zu 9 breiter als hoch ist](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## Überlagerungen und Menüs

@cards{cols="3"}
[Dialogfeld](/experimental/fluidui/reference/components/dialog/)
![Ein geöffnetes Dialogfeld mit dem Titel „Profil bearbeiten“, einer Beschreibung, einem Texteingabefeld und der Schaltfläche „Fertig“ über einem abgedunkelten Fenster mit der Schaltfläche „Dialogfeld öffnen“, über die es geöffnet wurde](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![Ein geöffnetes Dialogfeld mit dem Titel „Profil bearbeiten“, einer Beschreibung, einem Texteingabefeld und der Schaltfläche „Fertig“ über einem abgedunkelten Fenster mit der Schaltfläche „Dialogfeld öffnen“, über die es geöffnet wurde](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[Bestätigungsdialog](/experimental/fluidui/reference/components/alert-dialog/)
![Ein geöffneter Bestätigungsdialog mit der Frage „Dieses Projekt löschen?“, dem Warnhinweis, dass dies nicht rückgängig gemacht werden kann, sowie den Schaltflächen „Abbrechen“ und „Löschen“ über einem abgedunkelten Fenster mit der Schaltfläche „Projekt löschen“](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![Ein geöffneter Bestätigungsdialog mit der Frage „Dieses Projekt löschen?“, dem Warnhinweis, dass dies nicht rückgängig gemacht werden kann, sowie den Schaltflächen „Abbrechen“ und „Löschen“ über einem abgedunkelten Fenster mit der Schaltfläche „Projekt löschen“](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[Seitenleiste](/experimental/fluidui/reference/components/sheet/)
![Eine geöffnete Seitenleiste am rechten Rand mit dem Titel „Einstellungen“, einer Beschreibung, einem Eingabefeld für den Anzeigenamen, einem aktivierten Schalter für E-Mail-Benachrichtigungen und der Schaltfläche „Änderungen speichern“ über einem abgedunkelten Fenster](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![Eine geöffnete Seitenleiste am rechten Rand mit dem Titel „Einstellungen“, einer Beschreibung, einem Eingabefeld für den Anzeigenamen, einem aktivierten Schalter für E-Mail-Benachrichtigungen und der Schaltfläche „Änderungen speichern“ über einem abgedunkelten Fenster](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[Schublade](/experimental/fluidui/reference/components/drawer/)
![Ein geöffnetes Drawer-Element am unteren Fensterrand mit einem Ziehgriff, dem Titel „Tägliches Bewegungsziel“, einer Beschreibung, einem Schieberegler und einer Schaltfläche „Fertig“ über einem abgedunkelten Fenster](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![Ein geöffnetes Drawer-Element am unteren Fensterrand mit einem Ziehgriff, dem Titel „Tägliches Bewegungsziel“, einer Beschreibung, einem Schieberegler und einer Schaltfläche „Fertig“ über einem abgedunkelten Fenster](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[Popover](/experimental/fluidui/reference/components/popover/)
![Ein geöffnetes Popover unter der Schaltfläche „Abmessungen“ mit der Überschrift „Abmessungen“, einem dezenten Hinweis und zwei Eingabefeldern für Breite und Höhe](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![Ein geöffnetes Popover unter der Schaltfläche „Abmessungen“ mit der Überschrift „Abmessungen“, einem dezenten Hinweis und zwei Eingabefeldern für Breite und Höhe](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[Tooltip](/experimental/fluidui/reference/components/tooltip/)
![Eine Schaltfläche „Speichern“ mit dem kleinen, an ihrer linken Kante ausgerichteten Hinweis „Dokument speichern (Ctrl+S)“ darunter, neben einer Schaltfläche „Teilen“](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![Eine Schaltfläche „Speichern“ mit dem kleinen, an ihrer linken Kante ausgerichteten Hinweis „Dokument speichern (Ctrl+S)“ darunter, neben einer Schaltfläche „Teilen“](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[Hover-Karte](/experimental/fluidui/reference/components/hover-card/)
![Eine Zeile mit „Veröffentlicht von“ und dem Link @wails, unter dem eine geöffnete Karte mit dem Titel „Das Wails-Team“ und einer kurzen Beschreibung angezeigt wird](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![Eine Zeile mit „Veröffentlicht von“ und dem Link @wails, unter dem eine geöffnete Karte mit dem Titel „Das Wails-Team“ und einer kurzen Beschreibung angezeigt wird](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[Toast-Benachrichtigung](/experimental/fluidui/reference/components/toast/)
![Ein Fenster mit den Schaltflächen „Speichern“ und „Fehlschlagen“ sowie zwei Toast-Karten unten rechts: „Änderungen gespeichert“ mit den Schaltflächen „Rückgängig“ und „Schließen“ sowie eine rote Karte „Speichern nicht möglich“](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![Ein Fenster mit den Schaltflächen „Speichern“ und „Fehlschlagen“ sowie zwei Toast-Karten unten rechts: „Änderungen gespeichert“ mit den Schaltflächen „Rückgängig“ und „Schließen“ sowie eine rote Karte „Speichern nicht möglich“](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[Dropdown-Menü](/experimental/fluidui/reference/components/dropdown-menu/)
![Ein geöffnetes Menü unter der Schaltfläche „Mein Konto“ mit „Profil“ samt Tastenkürzel, „Abrechnung“, einem Trennstrich, der aktivierten Option „Kompakte Ansicht“ und „Hilfe“ mit einem Untermenüpfeil](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![Ein geöffnetes Menü unter der Schaltfläche „Mein Konto“ mit „Profil“ samt Tastenkürzel, „Abrechnung“, einem Trennstrich, der aktivierten Option „Kompakte Ansicht“ und „Hilfe“ mit einem Untermenüpfeil](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[Kontextmenü](/experimental/fluidui/reference/components/context-menu/)
![Eine Dateizeile namens Quarterly report.pdf mit einem daneben geöffneten Menü, das „Öffnen“, „Umbenennen“, einen Trennstrich und das rot dargestellte „In den Papierkorb verschieben“ enthält](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![Eine Dateizeile namens Quarterly report.pdf mit einem daneben geöffneten Menü, das „Öffnen“, „Umbenennen“, einen Trennstrich und das rot dargestellte „In den Papierkorb verschieben“ enthält](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[Befehl](/experimental/fluidui/reference/components/command/)
![Eine Befehlspalette mit einem Suchfeld mit dem Text „Befehl eingeben oder suchen“ sowie zwei Aktionsgruppen, „Datei“ und „Ansicht“, wobei jede Aktion ihr Tastenkürzel zeigt](/assets/fluidui/reference/command-dark.webp?theme=dark)
![Eine Befehlspalette mit einem Suchfeld mit dem Text „Befehl eingeben oder suchen“ sowie zwei Aktionsgruppen, „Datei“ und „Ansicht“, wobei jede Aktion ihr Tastenkürzel zeigt](/assets/fluidui/reference/command-light.webp?theme=light)
---
[Menüleiste](/experimental/fluidui/reference/components/menubar/)
![Eine Zeile mit dem Text „Letzte Aktion: keine“ über einer Menüleiste mit „Datei“, „Bearbeiten“ und „Ansicht“ sowie darunter dem geöffneten Menü „Datei“ mit „Neues Fenster“, „Öffnen“, einem Trennstrich und „Beenden“, jeweils mit Tastenkürzel](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![Eine Zeile mit dem Text „Letzte Aktion: keine“ über einer Menüleiste mit „Datei“, „Bearbeiten“ und „Ansicht“ sowie darunter dem geöffneten Menü „Datei“ mit „Neues Fenster“, „Öffnen“, einem Trennstrich und „Beenden“, jeweils mit Tastenkürzel](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## Navigation

@cards{cols="3"}
[Registerkarten](/experimental/fluidui/reference/components/tabs/)
![Eine Reihe aus drei Registerkarten, „Konto“, „Passwort“ und dem abgeblendeten „Abrechnung“, wobei „Konto“ ausgewählt ist und darunter die zugehörige Karte mit einem Feld für den Anzeigenamen angezeigt wird](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![Eine Reihe aus drei Registerkarten, „Konto“, „Passwort“ und dem abgeblendeten „Abrechnung“, wobei „Konto“ ausgewählt ist und darunter die zugehörige Karte mit einem Feld für den Anzeigenamen angezeigt wird](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[Akkordeon](/experimental/fluidui/reference/components/accordion/)
![Eine Liste mit drei Fragen und Aufklapp-Pfeilen; die erste zum Versand ist geöffnet und zeigt ihre Antwort, die beiden anderen sind geschlossen](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![Eine Liste mit drei Fragen und Aufklapp-Pfeilen; die erste zum Versand ist geöffnet und zeigt ihre Antwort, die beiden anderen sind geschlossen](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[Einklappbarer Bereich](/experimental/fluidui/reference/components/collapsible/)
![Eine umrandete Schaltfläche mit der Beschriftung „Geänderte Dateien anzeigen“ und einem Aufklappsymbol sowie darunter eine geöffnete Liste mit drei Dateinamen](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![Eine umrandete Schaltfläche mit der Beschriftung „Geänderte Dateien anzeigen“ und einem Aufklappsymbol sowie darunter eine geöffnete Liste mit drei Dateinamen](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[Brotkrümelnavigation](/experimental/fluidui/reference/components/breadcrumb/)
![Ein Pfad aus „Start“, „Komponenten“ und „Brotkrümelnavigation“, durch Pfeile getrennt und mit dem letzten Eintrag in Fettschrift, über einer Zeile mit der Aufforderung, auf ein Pfadelement zu klicken](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![Ein Pfad aus „Start“, „Komponenten“ und „Brotkrümelnavigation“, durch Pfeile getrennt und mit dem letzten Eintrag in Fettschrift, über einer Zeile mit der Aufforderung, auf ein Pfadelement zu klicken](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[Pfadleiste](/experimental/fluidui/reference/components/path-bar/)
![Ein Pfad aus fünf Schritten, „Start“, „Projekte“, „website“, „assets“ und „images“, durch Pfeile getrennt und mit hervorgehobenem letzten Schritt, über einer Zeile mit der Aufforderung, auf einen Ordner zu klicken](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![Ein Pfad aus fünf Schritten, „Start“, „Projekte“, „website“, „assets“ und „images“, durch Pfeile getrennt und mit hervorgehobenem letzten Schritt, über einer Zeile mit der Aufforderung, auf einen Ordner zu klicken](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[Seitennavigation](/experimental/fluidui/reference/components/pagination/)
![Eine Reihe mit den Seitennummern 1 bis 12, wobei Seite 4 als aktuelle Seite umrandet ist, über einer Zeile mit dem Text „Seite 4 von 12“](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![Eine Reihe mit den Seitennummern 1 bis 12, wobei Seite 4 als aktuelle Seite umrandet ist, über einer Zeile mit dem Text „Seite 4 von 12“](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[Navigationsmenü](/experimental/fluidui/reference/components/navigation-menu/)
![Eine Menüleiste mit „Anleitungen“, „Komponenten“ und „Änderungsprotokoll“; darunter ist das Popup „Anleitungen“ mit der Überschrift „Toolkit kennenlernen“ und den beiden dezenten Schaltflächen „Installation“ und „Erste App“ geöffnet](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![Eine Menüleiste mit „Anleitungen“, „Komponenten“ und „Änderungsprotokoll“; darunter ist das Popup „Anleitungen“ mit der Überschrift „Toolkit kennenlernen“ und den beiden dezenten Schaltflächen „Installation“ und „Erste App“ geöffnet](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[Seitenleiste](/experimental/fluidui/reference/components/sidebar/)
![Eine hohe Seitenleiste mit der Überschrift „Acme“, in der Posteingang, Projekte, Kalender und Einstellungen aufgeführt sind. Der Posteingang ist aktiv und in der Fußzeile steht „Angemeldet als Alex“. Daneben fordert eine Textzeile zur Auswahl eines Ziels auf](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![Eine hohe Seitenleiste mit der Überschrift „Acme“, in der Posteingang, Projekte, Kalender und Einstellungen aufgeführt sind. Der Posteingang ist aktiv und in der Fußzeile steht „Angemeldet als Alex“. Daneben fordert eine Textzeile zur Auswahl eines Ziels auf](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[Quellenliste](/experimental/fluidui/reference/components/source-list/)
![Eine getönte Seitenleiste mit dem Abschnitt „Favoriten“, der „Zuletzt verwendet“, „Dokumente“ und „Downloads“ enthält, sowie dem Abschnitt „Orte“ mit „Macintosh HD“ und „Cloud“. „Zuletzt verwendet“ ist ausgewählt; daneben steht der Name der Auswahl](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![Eine getönte Seitenleiste mit dem Abschnitt „Favoriten“, der „Zuletzt verwendet“, „Dokumente“ und „Downloads“ enthält, sowie dem Abschnitt „Orte“ mit „Macintosh HD“ und „Cloud“. „Zuletzt verwendet“ ist ausgewählt; daneben steht der Name der Auswahl](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[Karussell](/experimental/fluidui/reference/components/carousel/)
![Eine Karte mit dem Titel „Berge“, Foto 1 von 4, in einem Karussell. Auf beiden Seiten befindet sich jeweils eine runde Pfeilschaltfläche zum Wechseln zum vorherigen beziehungsweise nächsten Element](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![Eine Karte mit dem Titel „Berge“, Foto 1 von 4, in einem Karussell. Auf beiden Seiten befindet sich jeweils eine runde Pfeilschaltfläche zum Wechseln zum vorherigen beziehungsweise nächsten Element](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[Kartenstapel](/experimental/fluidui/reference/components/card-stack/)
![Eine Karte mit dem Titel „Konto erstellen“, Schritt 1 von 3. Dahinter sind die Ränder zweier weiterer Karten sichtbar. Unten rechts befinden sich ein Zähler mit 1 / 3 sowie Pfeile zum vorherigen und nächsten Element](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![Eine Karte mit dem Titel „Konto erstellen“, Schritt 1 von 3. Dahinter sind die Ränder zweier weiterer Karten sichtbar. Unten rechts befinden sich ein Zähler mit 1 / 3 sowie Pfeile zum vorherigen und nächsten Element](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## Layout

@cards{cols="3"}
[Flex](/experimental/fluidui/reference/components/flex/)
![Eine Release-Karte: eine Zeile mit dem Titel „Release 2.4“ und rechts den Schaltflächen „Teilen“ und „Veröffentlichen“, eine umbrochene Zeile mit Tags, eine Trennlinie sowie eine Fußzeile mit einem Datum links und einer Größe rechts](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![Eine Release-Karte: eine Zeile mit dem Titel „Release 2.4“ und rechts den Schaltflächen „Teilen“ und „Veröffentlichen“, eine umbrochene Zeile mit Tags, eine Trennlinie sowie eine Fußzeile mit einem Datum links und einer Größe rechts](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[Raster](/experimental/fluidui/reference/components/grid/)
![Drei gleich große Karten mit den Titeln „Besucher“, „Bestellungen“ und „Umsatz“ in einer Reihe, jeweils mit einer großen Zahl. Eine vierte Karte mit dem Titel „Zusammenfassung“ und einer Textzeile erstreckt sich darunter über die gesamte Breite](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![Drei gleich große Karten mit den Titeln „Besucher“, „Bestellungen“ und „Umsatz“ in einer Reihe, jeweils mit einer großen Zahl. Eine vierte Karte mit dem Titel „Zusammenfassung“ und einer Textzeile erstreckt sich darunter über die gesamte Breite](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[Scrollbereich](/experimental/fluidui/reference/components/scroll-area/)
![Ein umrandetes Feld mit einer Liste von Versionen ab 2.30.0 in absteigender Reihenfolge. Die Liste wird am unteren Rand des Felds abgeschnitten und besitzt eine Scrollleiste. Darunter fordert eine Zeile zum Scrollen durch die Liste auf](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![Ein umrandetes Feld mit einer Liste von Versionen ab 2.30.0 in absteigender Reihenfolge. Die Liste wird am unteren Rand des Felds abgeschnitten und besitzt eine Scrollleiste. Darunter fordert eine Zeile zum Scrollen durch die Liste auf](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[Größenveränderbar](/experimental/fluidui/reference/components/resizable/)
![Zwei Karten nebeneinander: „Ordner“ links und „Nachricht“ rechts. Dazwischen befindet sich eine Trennleiste mit Ziehgriff](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![Zwei Karten nebeneinander: „Ordner“ links und „Nachricht“ rechts. Dazwischen befindet sich eine Trennleiste mit Ziehgriff](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[Andockbarer Arbeitsbereich](/experimental/fluidui/reference/components/dock-workspace/)
![Ein Arbeitsbereich mit einer Registerkartengruppe „Dateien“ links, einer Editorgruppe mit main.go und notes.md oben rechts sowie einer Gruppe „Konsole“ darunter. Jede Gruppe besitzt eine Registerkartenleiste](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![Ein Arbeitsbereich mit einer Registerkartengruppe „Dateien“ links, einer Editorgruppe mit main.go und notes.md oben rechts sowie einer Gruppe „Konsole“ darunter. Jede Gruppe besitzt eine Registerkartenleiste](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[Schreibrichtung](/experimental/fluidui/reference/components/direction/)
![Ein Formular mit Schreibrichtung von rechts nach links: rechts eine arabische Beschriftung für den Benutzernamen, ein Textfeld mit arabischem Platzhaltertext und zwei arabisch beschriftete Schaltflächen für „Speichern“ und „Abbrechen“, die am rechten Rand beginnen](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![Ein Formular mit Schreibrichtung von rechts nach links: rechts eine arabische Beschriftung für den Benutzernamen, ein Textfeld mit arabischem Platzhaltertext und zwei arabisch beschriftete Schaltflächen für „Speichern“ und „Abbrechen“, die am rechten Rand beginnen](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[Schwenken und Zoomen](/experimental/fluidui/reference/components/pan-zoom/)
![Eine gepunktete Arbeitsfläche mit einer Karte namens „Launch-Poster“ und einer Textzeile, die zum Zoomen durch Scrollen und zum Schwenken durch Ziehen des Hintergrunds auffordert](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![Eine gepunktete Arbeitsfläche mit einer Karte namens „Launch-Poster“ und einer Textzeile, die zum Zoomen durch Scrollen und zum Schwenken durch Ziehen des Hintergrunds auffordert](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## Daten

@cards{cols="3"}
[Datenraster](/experimental/fluidui/reference/components/data-grid/)
![Ein Datenraster mit Dateien und den Spalten „Name“, „Art“, „Größe“ und „Geändert“, einer Kopfzeile mit Steuerelementen zum Sortieren und Ändern der Größe sowie einer Fußzeile mit Zeilenanzahl, Seitengröße und Seitennavigation](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![Ein Datenraster mit Dateien und den Spalten „Name“, „Art“, „Größe“ und „Geändert“, einer Kopfzeile mit Steuerelementen zum Sortieren und Ändern der Größe sowie einer Fußzeile mit Zeilenanzahl, Seitengröße und Seitennavigation](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[Tabelle](/experimental/fluidui/reference/components/table/)
![Eine Tabelle mit vier Rechnungen und den Spalten „Rechnung“, „Kunde“, „Status“ und „Betrag“. Die Beträge sind rechtsbündig ausgerichtet](/assets/fluidui/reference/table-dark.webp?theme=dark)
![Eine Tabelle mit vier Rechnungen und den Spalten „Rechnung“, „Kunde“, „Status“ und „Betrag“. Die Beträge sind rechtsbündig ausgerichtet](/assets/fluidui/reference/table-light.webp?theme=light)
---
[Datentabelle](/experimental/fluidui/reference/components/data-table/)
![Eine Datentabelle mit Rechnungen, einem Suchfeld, einer Schaltfläche „Spalten“, sortierbaren Spaltenüberschriften, einem Kontrollkästchen in jeder Zeile sowie einer Fußzeile mit Seitennavigation und Anzahl der ausgewählten Einträge](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![Eine Datentabelle mit Rechnungen, einem Suchfeld, einer Schaltfläche „Spalten“, sortierbaren Spaltenüberschriften, einem Kontrollkästchen in jeder Zeile sowie einer Fußzeile mit Seitennavigation und Anzahl der ausgewählten Einträge](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[Baumansicht](/experimental/fluidui/reference/components/tree-view/)
![Eine Baumansicht eines Go-Projekts mit geöffneten Ordnern cmd und internal, Dateisymbolen, der Dateigröße hinter jedem Namen und ausgewählter Serverdatei](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![Eine Baumansicht eines Go-Projekts mit geöffneten Ordnern cmd und internal, Dateisymbolen, der Dateigröße hinter jedem Namen und ausgewählter Serverdatei](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[Virtuelle Liste](/experimental/fluidui/reference/components/virtual-list/)
![Eine scrollbare Liste nummerierter Protokollzeilen in einer nichtproportionalen Schrift. Eine Zeile darunter gibt an, welche ausgewählt ist](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![Eine scrollbare Liste nummerierter Protokollzeilen in einer nichtproportionalen Schrift. Eine Zeile darunter gibt an, welche ausgewählt ist](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[Virtuelles Raster](/experimental/fluidui/reference/components/virtual-grid/)
![Ein Raster aus Fotokarten, jeweils mit einer farbigen Vorschau und einem Dateinamen. Eine Karte ist ausgewählt und eine Zeile darunter gibt an, welche](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![Ein Raster aus Fotokarten, jeweils mit einer farbigen Vorschau und einem Dateinamen. Eine Karte ist ausgewählt und eine Zeile darunter gibt an, welche](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[Diagramm](/experimental/fluidui/reference/components/chart/)
![Ein Balkendiagramm der monatlichen Besuche über sechs Monate mit einem blauen Balken „Web“ und einem zweiten Balken „Mobil“ für jeden Monat, einer Legende und einer Zeile darunter](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![Ein Balkendiagramm der monatlichen Besuche über sechs Monate mit einem blauen Balken „Web“ und einem zweiten Balken „Mobil“ für jeden Monat, einer Legende und einer Zeile darunter](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[Wabenraster](/experimental/fluidui/reference/components/honeycomb/)
![Ein beschriftetes Raster aus sechseckigen Kacheln, eine pro Stadt, die jeweils die Anzahl der Bestellungen anzeigt und abhängig von dieser Zahl von Hell- bis Dunkelviolett eingefärbt ist; darunter befindet sich eine Legende von 18 bis 95](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![Ein beschriftetes Raster aus sechseckigen Kacheln, eine pro Stadt, die jeweils die Anzahl der Bestellungen anzeigt und abhängig von dieser Zahl von Hell- bis Dunkelviolett eingefärbt ist; darunter befindet sich eine Legende von 18 bis 95](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[Inspektorliste](/experimental/fluidui/reference/components/inspector-list/)
![Eine Liste von CSS-Deklarationen für button.primary, jeweils mit einem Kontrollkästchen, einem Namen, einem Wert und einer Quellzeile. Eine Farbe wird mit einem blauen Farbfeld dargestellt und eine Deklaration ist durchgestrichen](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![Eine Liste von CSS-Deklarationen für button.primary, jeweils mit einem Kontrollkästchen, einem Namen, einem Wert und einer Quellzeile. Eine Farbe wird mit einem blauen Farbfeld dargestellt und eine Deklaration ist durchgestrichen](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[Gliederungsansicht](/experimental/fluidui/reference/components/outline-view/)
![Die Gliederung eines HTML-Dokuments mit geöffneten Elementen html, body und main. Jedes Element wird als Tag dargestellt und eine Zeile darunter gibt an, welches Element ausgewählt ist](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![Die Gliederung eines HTML-Dokuments mit geöffneten Elementen html, body und main. Jedes Element wird als Tag dargestellt und eine Zeile darunter gibt an, welches Element ausgewählt ist](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[Box-Modell](/experimental/fluidui/reference/components/box-model/)
![Verschachtelte, mit „Außenabstand“, „Rahmen“ und „Innenabstand“ beschriftete Felder um ein Inhaltsfeld mit den Abmessungen 320 × 96](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![Verschachtelte, mit „Außenabstand“, „Rahmen“ und „Innenabstand“ beschriftete Felder um ein Inhaltsfeld mit den Abmessungen 320 × 96](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[Pixelraster](/experimental/fluidui/reference/components/pixel-grid/)
![Ein Zellenraster, in dem rote Zellen ein Herz bilden, mit einer Zeile darunter, die angibt, über welcher Zeile und Spalte sich der Zeiger befindet](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![Ein Zellenraster, in dem rote Zellen ein Herz bilden, mit einer Zeile darunter, die angibt, über welcher Zeile und Spalte sich der Zeiger befindet](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[Kraftgerichteter Graph](/experimental/fluidui/reference/components/force-graph/)
![Ein Graph aus sieben Go-Paketen, dargestellt als farbige, durch Linien verbundene Kreise, wobei das Server-Paket ausgewählt ist und eine Zeile darunter seinen Namen angibt](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![Ein Graph aus sieben Go-Paketen, dargestellt als farbige, durch Linien verbundene Kreise, wobei das Server-Paket ausgewählt ist und eine Zeile darunter seinen Namen angibt](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[Ablaufdiagramm](/experimental/fluidui/reference/components/flow/)
![Eine Arbeitsablauf-Zeichenfläche auf gepunktetem Hintergrund mit einem Webhook-Knoten, der mit den Knoten „Validieren“ und „Speichern“ verbunden ist, die beide mit einem „Benachrichtigen“-Knoten verbunden sind, sowie Pfeilen und einer Beschriftung in einer Zeile](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![Eine Arbeitsablauf-Zeichenfläche auf gepunktetem Hintergrund mit einem Webhook-Knoten, der mit den Knoten „Validieren“ und „Speichern“ verbunden ist, die beide mit einem „Benachrichtigen“-Knoten verbunden sind, sowie Pfeilen und einer Beschriftung in einer Zeile](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## Dokumente

@cards{cols="3"}
[Markdown-Ansicht](/experimental/fluidui/reference/components/markdown-view/)
![Ein Markdown-Dokument mit der Überschrift „Erste Schritte“, einem Link, einer zweispaltigen Befehlstabelle, einem Go-Codeblock und einer Zeile darunter für den letzten Link](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![Ein Markdown-Dokument mit der Überschrift „Erste Schritte“, einem Link, einer zweispaltigen Befehlstabelle, einem Go-Codeblock und einer Zeile darunter für den letzten Link](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[Textansicht](/experimental/fluidui/reference/components/text-view/)
![Eine Go-Quelldatei mit Zeilennummern sowie syntaktisch farblich hervorgehobenen Schlüsselwörtern, Zeichenketten und Funktionsaufrufen](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![Eine Go-Quelldatei mit Zeilennummern sowie syntaktisch farblich hervorgehobenen Schlüsselwörtern, Zeichenketten und Funktionsaufrufen](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[Rich-Text-Editor](/experimental/fluidui/reference/components/rich-text-editor/)
![Ein Editor mit Versionshinweisen, die eine Überschrift, einen Absatz mit fett und kursiv gesetzten Wörtern sowie eine Aufzählung enthalten, und einer Zeichenanzahl darunter](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![Ein Editor mit Versionshinweisen, die eine Überschrift, einen Absatz mit fett und kursiv gesetzten Wörtern sowie eine Aufzählung enthalten, und einer Zeichenanzahl darunter](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[Diff-Ansicht](/experimental/fluidui/reference/components/diff-view/)
![Ein einheitliches Diff einer Go-Funktion, in dem eine Zeile rot entfernt und zwei Zeilen grün hinzugefügt sind, mit Zeilennummern links](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![Ein einheitliches Diff einer Go-Funktion, in dem eine Zeile rot entfernt und zwei Zeilen grün hinzugefügt sind, mit Zeilennummern links](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[Terminal](/experimental/fluidui/reference/components/terminal/)
![Eine Schaltfläche „Tests ausführen“ über einem Terminal mit grüner Eingabeaufforderung, dem Befehl go test, einer Zeile für ein erfolgreich getestetes Paket, einer Zeile mit rotem FAIL und einer neuen Eingabeaufforderung](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![Eine Schaltfläche „Tests ausführen“ über einem Terminal mit grüner Eingabeaufforderung, dem Befehl go test, einer Zeile für ein erfolgreich getestetes Paket, einer Zeile mit rotem FAIL und einer neuen Eingabeaufforderung](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## Medien

@cards{cols="3"}
[Karte](/experimental/fluidui/reference/components/map/)
![Eine Karte Westeuropas mit drei Markierungen für London, Paris und Berlin, Zoom-Schaltflächen in einer Ecke und einer Attributionszeile am unteren Rand, über einer Zeile, die zum Ziehen, Scrollen und Anklicken einer Markierung auffordert](/assets/fluidui/reference/map-dark.webp?theme=dark)
![Eine Karte Westeuropas mit drei Markierungen für London, Paris und Berlin, Zoom-Schaltflächen in einer Ecke und einer Attributionszeile am unteren Rand, über einer Zeile, die zum Ziehen, Scrollen und Anklicken einer Markierung auffordert](/assets/fluidui/reference/map-light.webp?theme=light)
---
[PDF-Betrachter](/experimental/fluidui/reference/components/pdf-viewer/)
![Ein PDF-Betrachter mit einer Symbolleiste aus Seitenpfeilen, einem Seitenfeld und Zoom-Schaltflächen, einer Spalte mit Seitenminiaturen links und daneben dem Titelblatt der Broschüre „This is Wales“, das eine Hafenstadt mit bunten Häusern unter einem Kirchturm zeigt](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![Ein PDF-Betrachter mit einer Symbolleiste aus Seitenpfeilen, einem Seitenfeld und Zoom-Schaltflächen, einer Spalte mit Seitenminiaturen links und daneben dem Titelblatt der Broschüre „This is Wales“, das eine Hafenstadt mit bunten Häusern unter einem Kirchturm zeigt](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[Bildvergleich](/experimental/fluidui/reference/components/image-comparison/)
![Eine zweimal dargestellte Landschaft, links von einer vertikalen Trennlinie in kühlen und rechts davon in warmen Farben, mit den Beschriftungen „Original“ und „Farbkorrigiert“ in den Ecken sowie einem runden Griff auf der Trennlinie](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![Eine zweimal dargestellte Landschaft, links von einer vertikalen Trennlinie in kühlen und rechts davon in warmen Farben, mit den Beschriftungen „Original“ und „Farbkorrigiert“ in den Ecken sowie einem runden Griff auf der Trennlinie](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[Video](/experimental/fluidui/reference/components/video/)
![Das laufende Musikvideo „Lion“ von Casi mit einer Reihe von Steuerelementen darunter: Pause, Zeitleiste, Zeitangabe, Stummschaltung, Lautstärke und Vollbild](/assets/fluidui/reference/video-dark.webp?theme=dark)
![Das laufende Musikvideo „Lion“ von Casi mit einer Reihe von Steuerelementen darunter: Pause, Zeitleiste, Zeitangabe, Stummschaltung, Lautstärke und Vollbild](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## Unterhaltung

@cards{cols="3"}
[Unterhaltung](/experimental/fluidui/reference/components/conversation/)
![Ein Chat zwischen einem Benutzer und einem Assistenten: zwei Benutzernachrichten und eine Antwort des Assistenten mit einer als abgeschlossen markierten Zeile „config.go lesen“ und einer als laufend markierten Zeile „go test ausführen“](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![Ein Chat zwischen einem Benutzer und einem Assistenten: zwei Benutzernachrichten und eine Antwort des Assistenten mit einer als abgeschlossen markierten Zeile „config.go lesen“ und einer als laufend markierten Zeile „go test ausführen“](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[Nachrichtenlaufleiste](/experimental/fluidui/reference/components/message-scroller/)
![Ein scrollbarer Verlauf mit einer „Heute“-Markierung, gefolgt von abwechselnden Nachrichten eines Benutzers und des CI-Systems, sowie einer Bildlaufleiste rechts](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![Ein scrollbarer Verlauf mit einer „Heute“-Markierung, gefolgt von abwechselnden Nachrichten eines Benutzers und des CI-Systems, sowie einer Bildlaufleiste rechts](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[Nachricht](/experimental/fluidui/reference/components/message/)
![Drei Nachrichten: rechts eine Benutzernachricht, links eine Nachricht von Riley mit dem Status „Gesehen“ und den Aktionen „Antworten“ und „Kopieren“ sowie ein Systemhinweis, dass Riley beigetreten ist](/assets/fluidui/reference/message-dark.webp?theme=dark)
![Drei Nachrichten: rechts eine Benutzernachricht, links eine Nachricht von Riley mit dem Status „Gesehen“ und den Aktionen „Antworten“ und „Kopieren“ sowie ein Systemhinweis, dass Riley beigetreten ist](/assets/fluidui/reference/message-light.webp?theme=light)
---
[Sprechblase](/experimental/fluidui/reference/components/bubble/)
![Eine empfangene Sprechblase mit dem Text „Mittagessen um zwölf“ und rechts eine gesendete Sprechblase mit einer „Gefällt mir“-Reaktion und der Anzahl 2](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![Eine empfangene Sprechblase mit dem Text „Mittagessen um zwölf“ und rechts eine gesendete Sprechblase mit einer „Gefällt mir“-Reaktion und der Anzahl 2](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[Nachrichteneditor](/experimental/fluidui/reference/components/composer/)
![Ein Nachrichtenfeld mit dem Platzhalter „Antwort schreiben“, einem Hinweis zu Enter und Shift+Enter sowie einer Schaltfläche „Senden“, darunter eine Statuszeile](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![Ein Nachrichtenfeld mit dem Platzhalter „Antwort schreiben“, einem Hinweis zu Enter und Shift+Enter sowie einer Schaltfläche „Senden“, darunter eine Statuszeile](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[Prompt-Eingabe](/experimental/fluidui/reference/components/prompt-input/)
![Ein mehrzeiliges Prompt-Feld mit dem Platzhalter „Den Assistenten bitten, etwas zu ändern“, einem Hinweis am unteren Rand und einer Schaltfläche „Senden“, darunter eine Statuszeile](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![Ein mehrzeiliges Prompt-Feld mit dem Platzhalter „Den Assistenten bitten, etwas zu ändern“, einem Hinweis am unteren Rand und einer Schaltfläche „Senden“, darunter eine Statuszeile](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[Anhang](/experimental/fluidui/reference/components/attachment/)
![Drei Dateichips: report.pdf ist fertig und verfügt über eine Schaltfläche zum Entfernen, design-assets.zip wird mit 60 Prozent hochgeladen und contract.docx befindet sich in einem Fehlerzustand](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![Drei Dateichips: report.pdf ist fertig und verfügt über eine Schaltfläche zum Entfernen, design-assets.zip wird mit 60 Prozent hochgeladen und contract.docx befindet sich in einem Fehlerzustand](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[Markierung](/experimental/fluidui/reference/components/marker/)
![Eine „Heute“-Markierung über einer Nachricht und darunter eine Markierung „Ungelesene Nachrichten“ mit dem Hinweis, dass hier neue Aktivitäten beginnen](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![Eine „Heute“-Markierung über einer Nachricht und darunter eine Markierung „Ungelesene Nachrichten“ mit dem Hinweis, dass hier neue Aktivitäten beginnen](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[Denkprozess](/experimental/fluidui/reference/components/reasoning/)
![Zwei Denkprozesszeilen: eine geöffnete Zeile „Gedanke“ mit zwei Markdown-Absätzen und eine noch laufende Zeile „Denken“](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![Zwei Denkprozesszeilen: eine geöffnete Zeile „Gedanke“ mit zwei Markdown-Absätzen und eine noch laufende Zeile „Denken“](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[Werkzeugaufruf](/experimental/fluidui/reference/components/tool-call/)
![Vier Werkzeugaufrufzeilen: ein abgeschlossener Lesevorgang, ein geöffneter Bearbeitungsvorgang mit farbigem Diff, eine laufende Bash-Zeile und eine fehlgeschlagene Bash-Zeile](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![Vier Werkzeugaufrufzeilen: ein abgeschlossener Lesevorgang, ein geöffneter Bearbeitungsvorgang mit farbigem Diff, eine laufende Bash-Zeile und eine fehlgeschlagene Bash-Zeile](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[Arbeitsgruppe](/experimental/fluidui/reference/components/work-group/)
![Eine eingeklappte Arbeitsgruppe mit dem Text „2 Befehle ausgeführt und 2 Dateien gelesen“ über einer geöffneten laufenden Gruppe, die einen abgeschlossenen Lesevorgang und einen laufenden go-test-Vorgang zeigt](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![Eine eingeklappte Arbeitsgruppe mit dem Text „2 Befehle ausgeführt und 2 Dateien gelesen“ über einer geöffneten laufenden Gruppe, die einen abgeschlossenen Lesevorgang und einen laufenden go-test-Vorgang zeigt](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[Aufgabenliste](/experimental/fluidui/reference/components/task-list/)
![Eine Liste mit vier Schritten: Der erste ist abgehakt, der zweite als laufend markiert und zwei warten](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![Eine Liste mit vier Schritten: Der erste ist abgehakt, der zweite als laufend markiert und zwei warten](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[Plankarte](/experimental/fluidui/reference/components/plan-card/)
![Eine Plankarte mit einer Überschrift, drei nummerierten Schritten, einer Menüschaltfläche im Kopfbereich sowie den Schaltflächen „Weiter planen“ und „Plan umsetzen“ und einer Statuszeile darunter](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![Eine Plankarte mit einer Überschrift, drei nummerierten Schritten, einer Menüschaltfläche im Kopfbereich sowie den Schaltflächen „Weiter planen“ und „Plan umsetzen“ und einer Statuszeile darunter](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[Genehmigungsanfrage](/experimental/fluidui/reference/components/approval-request/)
![Eine Genehmigungskarte für einen Befehl, die den Befehl go test in Festbreitenschrift, den Grund und die Zeile „Warten auf Genehmigung“ mit den Schaltflächen „Ablehnen“ und „Genehmigen“ sowie einem Mehr-Menü zeigt; darunter befindet sich eine Statuszeile](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![Eine Genehmigungskarte für einen Befehl, die den Befehl go test in Festbreitenschrift, den Grund und die Zeile „Warten auf Genehmigung“ mit den Schaltflächen „Ablehnen“ und „Genehmigen“ sowie einem Mehr-Menü zeigt; darunter befindet sich eine Statuszeile](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[Fragebogen](/experimental/fluidui/reference/components/questionnaire/)
![Ein Fragebogen bei der ersten Frage „Arbeitsbereich auswählen“ mit den Optionen „Persönlich“ und „Team“, einem Fortschrittsbalken, den Schaltflächen „Zurück“ und „Weiter“ sowie einer Statuszeile darunter](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![Ein Fragebogen bei der ersten Frage „Arbeitsbereich auswählen“ mit den Optionen „Persönlich“ und „Team“, einem Fortschrittsbalken, den Schaltflächen „Zurück“ und „Weiter“ sowie einer Statuszeile darunter](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
