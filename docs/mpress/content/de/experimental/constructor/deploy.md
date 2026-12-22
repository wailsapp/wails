---
title: "Erstellen, paketieren und signieren"
description: "Benenne deine Anwendung, lege für jedes System fest, was „Paketieren“ erzeugt, signiere die Ergebnisse und verfolge den Build in der Pipeline – ausgehend von der Deploy-Phase des Constructors."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

Die Phase **Bereitstellen** macht aus dem Projekt etwas, das weitergegeben werden kann. In ihrem Bereich links wird festgelegt, wie die Anwendung heißt und was erstellt werden soll. **Erstellen** und **Paketieren** befinden sich am unteren Rand. Die **Pipeline** rechts zeigt jeden Schritt während seiner Ausführung an.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Bereitstellen: links die Identität der Anwendung und die von „Paketieren“ erzeugten Ergebnisse, darunter „Erstellen“ und „Paketieren“; rechts die Pipeline von den Ansichten über die Kompilierung bis zu den einzelnen Linux-Paketen" expand}

## Anwendung benennen

Oben im Bereich „Bereitstellen“ steht die Identität der Anwendung: **Produktname**, **Unternehmen**, **Anwendungs-ID**, **Version** und unter **Details** eine **Beschreibung**. Jeder Wert wird beim Verlassen des Feldes unter `project:` in `wails.yaml` gespeichert. Wenn du das Produkt umbenennst, wird auch ein Fenster umbenannt, dessen Titel dem alten Namen entsprach.

Für alle Systeme wird dasselbe Bild als Symbol verwendet: idealerweise eine quadratische PNG- oder JPEG-Datei mit 1024 × 1024, die als `build/appicon.png` gespeichert wird. Wähle mit **Ändern…** ein anderes Bild aus. Ein nicht quadratisches Bild wird abgelehnt; ein kleines wird mit dem Hinweis akzeptiert, dass es unscharf aussehen wird.

## Erstellen und paketieren

- **Erstellen** führt `wails3 build` aus: Es erstellt die Anwendung für diesen Computer, ohne sie zu paketieren.
- **Paketieren** führt `wails3 package` aus: Es erstellt die Anwendung und die unter **„Paketieren“ erzeugt** ausgewählten Pakete.

Die Konsole zeigt die Ausgabe an. Nach Abschluss steht in ihrer Überschrift „Erstellt“ oder „Paketiert“. Mit **Anzeigen** zeigst du das Ergebnis im Dateimanager an, mit **Erstellte Anwendung öffnen** startest du sie. Schlägt etwas fehl, nennt die Überschrift den Grund, der fehlgeschlagene Schritt wird in der Pipeline rot und die nachfolgenden Schritte werden als „Blockiert“ angezeigt.

## Von „Paketieren“ erzeugte Ergebnisse auswählen

**„Paketieren“ erzeugt** führt auf, was dieser Computer erzeugen kann. Die Anwendung selbst wird immer erstellt. Jedes Paket hat einen Schalter; mit dem danebenstehenden **>** öffnest du seine Einstellungen.

@tabs{sync-key="platform"}
[macOS]
- **Image-Datei** (`.dmg`): das Fenster, aus dem die Anwendung in „Programme“ gezogen wird. Standardmäßig aktiviert.

[Windows]
- **Installationsprogramm** (`.exe`): ein NSIS-Installationsprogramm. Standardmäßig aktiviert. Das integrierte Installationsprogramm ist in Go geschrieben. NSIS selbst wird daher nur für ein eigenes Skript, Definitionen oder eine andere Sprache als Englisch benötigt.
- **MSIX**.

[Linux]
- **Debian und Ubuntu** (`.deb`), **Fedora** (`.rpm`), **Arch** (`.pkg.tar.zst`) und **Void** (`.xbps`), die GTK und WebKitGTK vom System anfordern.
- **AppImage** bringt diese Komponenten mit. Standardmäßig aktiviert.

@end

Ihre Auswahl wird in `wails.yaml` als `formats:` unter dem jeweiligen System gespeichert. Fehlt das Tool für ein Paket, wird neben dessen Schalter eine Warnschaltfläche wie **Benötigt NSIS** angezeigt.

**Andere Zielsysteme** darunter führt die übrigen Systeme mit der jeweiligen Anzahl erzeugter Pakete auf. Wähle ein System aus, um festzulegen, was dafür erzeugt wird, und um es von hier aus zu paketieren, sofern dieser Computer dazu in der Lage ist. Unter **Werkzeuge** steht, was zum Erstellen für ein anderes System benötigt wird, etwa Docker oder Podman.

## Ergebnisse signieren

Aktiviere **Signieren**, um die von „Paketieren“ erzeugten Ergebnisse zu signieren, sodass sie auf einem fremden Computer ohne Warnung geöffnet werden. Ein Hinweis daneben gibt den erreichten Status an, etwa „Signiert und notarisiert“ oder „Nicht signiert“. Vor dem Signieren muss Folgendes konfiguriert sein:

@tabs{sync-key="platform"}
[macOS]
Eine **Signierungsidentität** oder eine **Zertifikatsdatei** (`.p12`) unter **Signierung** in den macOS-Einstellungen. Ohne beides wird eine Anwendung ad hoc und nur für diesen Mac signiert. Mit einem **Schlüsselbundprofil** aus `xcrun notarytool store-credentials` oder einem App-Store-Connect-API-Schlüssel samt dessen ID und Aussteller-ID notarisiert Package die Anwendung ebenfalls.

[Windows]
Eine **Zertifikatsdatei** (`.pfx`) oder ein **Zertifikatfingerabdruck** unter **Signierung** in den Windows-Einstellungen. Für einen Fingerabdruck ist SignTool erforderlich. Als **Zeitstempelserver** wird `http://timestamp.digicert.com` verwendet, sofern du keinen anderen festlegst.

[Linux]
Eine **PGP-Schlüsseldatei** unter **Signierung** in den Linux-Einstellungen. AppImages und Void-Pakete werden nicht signiert. Deaktiviere sie daher, um die übrigen Pakete zu signieren.

@end

„Signieren“ schreibt ein Profil namens `signed` nach `wails.yaml`. Ist die Option aktiviert, führt „Paketieren“ `wails3 build signed` aus. Falls `wails.yaml` bereits ein Profil dieses Namens enthält, das nicht von „Signieren“ geschrieben wurde, benenne es zuerst um.

## Einstellungen für die einzelnen Systeme

Das **>** neben einem Paket oder ein System unter **Andere Zielsysteme** öffnet dessen Einstellungen im Bereich **Zielsysteme**. Dieser ersetzt die Pipeline und die Konsole, bis du ihn schließt. Seine Registerkarten heißen **macOS**, **Windows**, **Linux**, **Standardwerte** und **Werkzeuge**.

@tabs{sync-key="platform"}
[macOS]
- **Anwendung**: die **macOS-Mindestversion**.
- **Image-Datei**: **Image-Datei gestalten…** öffnet einen Designer für das Fenster. Ziehe die Symbole an die gewünschte Position und wähle eine Größe sowie eine Hintergrundfarbe, einen Farbverlauf oder ein Bild. Änderungen werden fortlaufend in `build/darwin/dmg.json` gespeichert.
- **Signierung** und **Notarisierung**, wie oben beschrieben.

[Windows]
- **Installationsprogramm**: **Installieren für** alle oder nur die installierende Person, die **Sprache**, die **Verknüpfungen**, die **Komprimierung**, der **Installationsordner**, eine **Lizenzdatei** sowie bei einer Anwendung mit Webansicht, ob **WebView2** installiert werden soll, wenn es fehlt. Ein eigenes **Installationsskript** ersetzt das integrierte.
- **MSIX**: der **Herausgeber**, der mit dem Antragsteller des Zertifikats übereinstimmen muss, und das **Manifest**.
- **Signierung**, wie oben beschrieben.

[Linux]
- **Alle Pakete**: der **Betreuer** im Format `Name <email>`.
- Die **Abhängigkeiten** jedes Pakets sowie der **Abschnitt** eines `.deb`.
- **AppImage**: seine **Kategorien**, **GTK** 3 oder 4, **Aktualisierungsinformationen** und eine **Prüfsummendatei**.
- **Signierung**, siehe oben.

@end

Eine Einstellung stammt aus der `wails.yaml` des Projekts, andernfalls aus Ihren eigenen Standardwerten oder aus den integrierten Vorgaben. Die zugehörige Kennzeichnung gibt die Quelle an. Bewegen Sie den Mauszeiger über eine Einstellung, um sie für dieses Projekt festzulegen, zum Standardwert zurückzukehren oder sie mit **Als eigenen Standardwert für alle Projekte speichern** zu übernehmen. Die Registerkarte **Standardwerte** führt Ihre eigenen Standardwerte auf. Sie werden auf jedem System in `~/.config/wails/defaults.yaml` gespeichert oder unter `$XDG_CONFIG_HOME`, wenn dies festgelegt ist.

## Werkzeuge

Die Registerkarte **Werkzeuge** zeigt, was auf diesem Computer installiert ist. Nur Go ist zwingend erforderlich. Die übrigen Werkzeuge werden nur für die Pakete und Ziele benötigt, die sie angeben, beispielsweise NSIS, Docker oder Podman, Xcode oder SignTool. Bei einem fehlenden Werkzeug zeigt **Installationsanleitung** den Befehl für Ihr System an. Nachdem Sie das Werkzeug installiert haben, prüft **Erneut prüfen** den Status erneut.

## Die Pipeline

Die **Pipeline** visualisiert vor der Ausführung die Schritte für Build und Paketerstellung anhand des Plans von [Wake](/experimental/wake/), dem Build-System: die Ansichten, die Symbole, die Kompilierung, die Signierung und jedes Paket. Während der Ausführung leuchtet jeder Schritt auf und zeigt anschließend seine Dauer an oder „Aktuell“, wenn sich nichts geändert hat. Klicken Sie auf einen abgeschlossenen Schritt, um dessen Ausgaben anzuzeigen, oder auf einen fehlgeschlagenen Schritt, um den Grund in der Konsole zu sehen. Ziehen Sie, um sich in der Ansicht zu bewegen. Mit dem Mausrad, einer Aufzieh- oder Zuziehbewegung oder Strg+Scrollen zoomen Sie.

Ein vor Wake erstelltes Projekt wird mit einem Taskfile gebaut. Seine Deploy-Phase funktioniert, einige Einstellungen sind jedoch abgeblendet, und unter Sign steht „Nur Wake“. `wails3 migrate` kann ein solches Projekt noch nicht migrieren. Um es auf Wake umzustellen, erstellen Sie daher mit `wails3 init` ein neues Projekt und kopieren Sie Ihre `main.go`, `views/` und Bilder hinein, wie unter [Bekannte Einschränkungen](/experimental/fluidui/what-to-expect/) beschrieben.

Weiter: [Einstellungen und Tutorials](/experimental/constructor/settings/).
