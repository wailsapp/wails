---
title: "Settings, tutorials and the Start screen"
description: "Constructor's settings, its six tutorials, and what the Start screen offers: your recent projects, the templates, and fixing a project that moved."
slug: "experimental/constructor/settings"
sourcePath: "experimental/constructor/settings.md"
---

## Settings

Open **Settings…** from the More menu (**⋯**), or press Ctrl+, (⌘, on macOS). A change
applies at once and is kept for next time. **Back to how it comes** puts everything back.

| Setting | Choices |
| --- | --- |
| **Look** | Digital Wales, in the colours of the Wails brand, or Classic |
| **Light or dark** | As the desktop is, Light or Dark. The Appearance button in the top bar sets this too |
| **Brand gradients on highlights** | On or off, with Digital Wales |
| **Lights** | Up to four lights on Constructor's own controls, which start with one white light from above. Click one to place it on a round pad and set its strength and colour, or **+** to add one |
| **Text size** | Smaller, As it comes, Larger or Largest, for all of Constructor's text |
| **Interface font** | Inter, or another font found on your computer, from the next start |
| **Reduce motion** | Stills the animation of panels, the stage switcher and progress |
| **Tutorials on the Start screen** | On, or off to leave them out |
| **Font** and **Font size** | The Editor's, the font from the next start |
| **Values beside the code while paused** | On or off |
| **Values under the pointer while paused** | On or off |
| **Pause on panics** | Off, or on to stop at a panic when debugging |
| **Show the runtime's goroutines** | Off, or on to list Go's own in Goroutines |

The look of Constructor is not the look of your application. Your application's look,
Borealis or Australis, is chosen when you create it, and changed in the Inspector's
**Project** tab.

## Tutorials

Six tutorials teach Constructor by doing, each on a practice project of its own, so nothing
of yours is touched. They take about 18 minutes together.

| Tutorial | What you do | Time |
| --- | --- | --- |
| **Your first screen** | Add a button, say what it does, make it wider and run your app | 3 minutes |
| **Connect to Go** | Wire a button to Go, write one line of it, and try it in your app | 4 minutes |
| **See what your app did** | Run your app, press a button in it, and find that press on the Timeline | 3 minutes |
| **Bring it to life** | Give a button an entrance, and play it on the canvas. No build needed | 2 minutes |
| **Make a component** | Make a control of your own, keep it in the Library and use it on the page | 3 minutes |
| **Ship it** | Name your app and package it for someone else | 3 minutes |

Start one from the Start screen, or from **Help** › **Tutorial: <name>** in the menu. A card
in the corner says what to do next, and moves on by itself when you have done it, wherever
you did it. On the card:

- **Back** goes to the step before.
- **Skip step** goes on without it. On a step that later ones depend on, it says **Do it
  for me** and does it.
- **Leave tutorial** puts the card away and keeps your place. Pick it up again from the
  Start screen's **Continue**, or the menu's **Continue the Tutorial**.

A finished tutorial offers the next one. Its practice project is yours to keep, in a folder
called `Constructor tutorials` in your home folder.

## The Start screen

The Start screen opens when there is no project to open, and from **Start screen…** in the
More menu.

The first time, it welcomes you, with **Start the first tutorial**, **New project…** and
**Open folder…**, then the tutorials and the templates. Once you have projects, **Recent
projects** comes first, with the templates and tutorials beside it. A recent project whose
folder has gone says "Not found", with **Remove**.

The templates are in three tabs: **Starters** to begin from, **Layouts**, and **Examples**
of finished applications. Each is a picture of its window. Choose one to open **New
project** with it, as [Open Constructor](/experimental/constructor/#open-constructor)
shows.

### Hide the tutorials

If you don't want the tutorials, press **Hide** beside their heading. They leave the Start
screen for good, and **Undo** brings them back while the page is open. To see them again
later, turn on **Tutorials on the Start screen** in Settings, or choose **Tutorials…** from
the menu. They are still in the menu while they are hidden.

### A project that moved

A project made with a released `wails3` requires FluidUI's module like any other Go
dependency, so you can move it anywhere. One made by a `wails3` built from a Wails checkout
builds against that checkout instead, through a `replace` line in its `go.mod`. If you move
that project or the checkout, the line points at nothing, and opening the project shows the
Start screen with a note saying so. **Point at this toolkit** rewrites
the line for the checkout Constructor came from and opens the project. `wails3 edit
toolkit`, in the project's folder, does the same.

## What's new

Constructor shows what is new in FluidUI the first time it starts after an update. To read it
again, choose **What's new** from the More menu.
