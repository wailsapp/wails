---
title: "Constructor-Befehle"
description: "Die wails3-Befehle für Constructor und die damit bearbeiteten JSON-Ansichten."
slug: "experimental/constructor/commands"
sourcePath: "experimental/constructor/commands.md"
---

Dies sind die Befehle für Constructor und die damit bearbeiteten Ansichten. Die von jedem FluidUI-Projekt verwendeten Befehle wie `wails3 dev` und `wails3 build` finden Sie in der [Befehlsreferenz](/experimental/fluidui/reference/).

## Constructor öffnen

| Befehl | Funktion |
| --- | --- |
| `wails3 constructor [path] [--start]` | Öffnet das Projekt an dieser Stelle oder den Startbildschirm, um eines zu erstellen. Mit `--start` gibt der Pfad an, wo „Neues Projekt“ beginnt |
| `wails3 init -n <name> -t fluid-views` | Erstellt ein Projekt. Fügen Sie `--look australis` für das andere Erscheinungsbild oder `--no-git` hinzu, um das Repository wegzulassen |
| `wails3 edit` | Öffnet Constructor. Fügen Sie `--view <file>` hinzu, um eine Ansicht auszuwählen |

## Ansichten und Eigenschaften hinzufügen

| Befehl | Funktion |
| --- | --- |
| `wails3 edit sync` | Generiert die Bindings nach Änderungen am Go-Code neu; `wails3 dev` erledigt dies für Sie |
| `wails3 edit new view\|component\|theme <name>` | Fügt eine Ausgangsdatei hinzu |
| `wails3 edit add property <model>.<Name> <type>` | Fügt dem Go-Code einer Ansicht eine Eigenschaft hinzu und synchronisiert. `<type>` ist `string`, `bool`, `float64`, `[]string` oder eine Struct in der Form `Note` oder `[]Note`. Falls noch nicht vorhanden, wird sie mit einem `ID` und einem `Title` geschrieben |
| `wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>` | Fügt eine `func() error`-Methode hinzu und synchronisiert. `--trigger` vervollständigt ihren Kommentar. `--takes Note` macht daraus `func(row Note) error`, das von einer Listenzeile mit dieser Zeile aufgerufen wird |

## Go-Code lesen und ändern

| Befehl | Funktion |
| --- | --- |
| `wails3 edit code get <model>.<Name>` | Gibt den Go-Code einer Aktion als JSON aus, einschließlich des von `set` benötigten Hashes |
| `wails3 edit code set --hash <hash> <model>.<Name>` | Ersetzt den Go-Code einer Aktion durch die Standardeingabe. Wird abgelehnt, wenn die Datei seit `get` geändert wurde |
| `wails3 edit code get-file <file.go\|model\|model.Name>` | Gibt eine vollständige Go-Datei als JSON aus, selbst wenn sie nicht geparst werden kann |
| `wails3 edit code set-file --hash <hash> <file.go\|model\|model.Name>` | Ersetzt eine vollständige Go-Datei durch die Standardeingabe. Text, der nicht geparst werden kann, wird geschrieben; das Ergebnis nennt den Fehler |
| `wails3 edit code where <model>.<Name>` | Gibt aus, wo eine Eigenschaft oder Aktion deklariert ist |
| `wails3 edit code uses <name.view.json>` | Gibt für jedes Element des Modells einer Ansicht aus, ob es entfernt werden könnte, und andernfalls den Grund |
| `wails3 edit remove property [--type <type>] <model>.<Name>` | Entfernt eine Eigenschaft, die nirgends im Projekt verwendet wird, und synchronisiert. Wird mit Begründung abgelehnt, wenn sie von einer Ansicht oder in Go-Code verwendet wird oder einen Kommentar besitzt |
| `wails3 edit remove action <model>.<Name>` | Entfernt eine Aktion, die noch dem von `add action` geschriebenen Stub entspricht, und synchronisiert. Eine Aktion mit enthaltenem Code bleibt bestehen |

## Mit Datenobjekten arbeiten

| Befehl | Funktion |
| --- | --- |
| `wails3 edit data new [--fields <fields>] <object>` | Erstellt ein Datenobjekt und die dafür generierte Struct. Felder haben das Format `title!,body:text,done:bool`, wobei `!` ein Feld als erforderlich kennzeichnet. Als Typen sind `string`, `text`, `bool`, `int`, `float64`, `time` und `[]string` möglich. Die Ergebnisse sind JSON |
| `wails3 edit data list\|show` | Listet die Objekte auf oder gibt eine Datendatei aus |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | Fügt ein Feld hinzu oder stellt ein entferntes Feld wieder her |
| `wails3 edit data rename-field <object> <field> <name>` | Benennt ein Feld um, behält seine ID und Werte bei und ändert die Ansichten, die es verwenden |
| `wails3 edit data remove-field [--force] <object> <field>` | Entfernt ein Feld. Wird abgelehnt, wenn eine Ansicht es verwendet oder Datensätze einen Wert enthalten. Die Spalte bleibt bestehen |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | Schreibt eine Ansicht mit einer Liste, einem Formular sowie den Aktionen „Neu“, „Speichern“ und „Löschen“ |
| `wails3 edit data hook <object> <BeforeSave\|BeforeDelete>` | Fügt einen Stub für einen Hook in handgeschriebenem Go-Code hinzu |

## Projekt prüfen und Vorschau anzeigen

| Befehl | Funktion |
| --- | --- |
| `wails3 edit toolkit` | Repariert nach dem Verschieben des Projekts dessen Verknüpfung mit FluidUI |
| `wails3 edit eject [--view <file>]` | Schreibt eine Ansicht auf eine bestimmte Weise als Go-Code in `views/<name>_view.go` |
| `wails3 edit check --json` | Validiert Ansichten, Komponenten und Themes |
| `wails3 edit list --json` | Listet Komponenten, Eigenschaften und Theme-Tokens auf |
| `wails3 edit shot --out <file>` | Rendert eine Ansicht als PNG. Gebundener Text zeigt den Namen seiner Eigenschaft an. `--view`, `--dark`, `--width` und `--height` sind optional |

## Themes importieren

| Befehl | Funktion |
| --- | --- |
| `wails3 edit import theme <css> <name>` | Konvertiert ein shadcn-Stylesheet |
| `wails3 edit import shadcn <directory>` | Erstellt eine Arbeitsliste für die Konvertierung |
