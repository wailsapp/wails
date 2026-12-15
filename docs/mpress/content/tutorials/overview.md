---
title: "Tutorials"
description: "Learn Wails by building applications"
slug: "tutorials/overview"
sourcePath: "tutorials/overview.md"
---

Choose a guided lesson when you want to learn Wails by building something. Each lesson follows one project towards a concrete result.

If this is your first visit, complete [Installation](/quick-start/installation/) and [Your First App](/quick-start/first-app/) first.

## Choose a Tutorial

After your first app, follow the desktop lessons in this order:

| Lesson | What you will practise |
| --- | --- |
| [QR code service](/tutorials/01-creating-a-service/) | Exposing Go logic through a service and calling it from the frontend |
| [TODO list](/tutorials/02-todo-vanilla/) | Creating, updating and deleting application data |
| [Notes app](/tutorials/03-notes-vanilla/) | Using native dialogs and saving data to files |
| [Self-updating app](/tutorials/04-self-update-a-wails-app/) | Checking and applying updates from GitHub Releases |
| [Notes in Go with FluidUI](/tutorials/05-notes-fluidui/) | Writing a whole application in Go with no web frontend, drawn by the GPU and stored in SQLite (experimental) |

For an optional mobile lesson, follow [Your First Mobile App](/guides/mobile/first-mobile-app/). Mobile support is experimental.

If you're working on an existing app and need to complete a particular task, choose a [how-to guide](/quick-start/next-steps/#features) instead. For design background, use [Core Concepts](/concepts/architecture/).

@note{type="tip" title="New to Go?"}
Complete the [Go Tour](https://go.dev/tour/) before starting tutorials.

@end

## QR Code Service

![QR Code Example](/assets/qr1.png)

Learn the fundamentals of Wails services by building a QR code generator. This tutorial introduces you to the core concepts of organizing your application logic into reusable services.

**What you'll learn:**

- How to create and structure a Wails service
- Managing external Go dependencies
- Binding Go methods to your frontend
- Passing data between Go and JavaScript
- Organizing code for maintainability

**Best for:** First-time Wails users who want to understand the service architecture

<div style="text-align: center; margin-top: 1rem;">
<a class="mpress-link-button mpress-link-button-secondary" href="/tutorials/01-creating-a-service/"><span>Get Started</span><span class="mpress-link-button-icon" aria-hidden="true"><svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17.92 11.62a1 1 0 0 0-.21-.33l-5-5a1 1 0 1 0-1.42 1.42l3.3 3.29H7a1 1 0 0 0 0 2h7.59l-3.3 3.29a1 1 0 1 0 1.42 1.42l5-5a1 1 0 0 0 .21-1.09Z"/></svg></span></a>
</div>

---

### TODO List

![TODO List Application](/assets/todo-app.png)

Build a complete TODO list application with a beautiful, modern interface. This hands-on tutorial teaches you core Wails patterns through a practical, real-world application using vanilla JavaScript.

**What you'll learn:**

- Service-based architecture with thread-safe state management
- CRUD operations (Create, Read, Update, Delete)
- Type-safe bindings between Go and JavaScript
- Building modern UIs without framework complexity
- Proper error handling and validation patterns

**Time to complete:** ~20 minutes

**Best for:** Your first complete Wails application - perfect for understanding the fundamentals before adding framework complexity

<div style="text-align: center; margin-top: 1rem;">
<a class="mpress-link-button mpress-link-button-secondary" href="/tutorials/02-todo-vanilla/"><span>Get Started</span><span class="mpress-link-button-icon" aria-hidden="true"><svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17.92 11.62a1 1 0 0 0-.21-.33l-5-5a1 1 0 1 0-1.42 1.42l3.3 3.29H7a1 1 0 0 0 0 2h7.59l-3.3 3.29a1 1 0 1 0 1.42 1.42l5-5a1 1 0 0 0 .21-1.09Z"/></svg></span></a>
</div>

---

### Notes

![Notes Application](/assets/notes-app.png)

Build an Apple Notes-style application with native file dialogs and auto-save functionality. This tutorial demonstrates desktop-specific features like file operations, native dialogs, and professional UI patterns.

**What you'll learn:**

- Native file dialogs (Save, Open, Info)
- JSON-based data persistence
- Debounced auto-save patterns
- Professional two-column desktop layouts
- Working with file system operations in Go

**Time to complete:** ~30 minutes

**Best for:** Learning desktop-specific features like file operations and native OS dialogs

<div style="text-align: center; margin-top: 1rem;">
<a class="mpress-link-button mpress-link-button-secondary" href="/tutorials/03-notes-vanilla/"><span>Get Started</span><span class="mpress-link-button-icon" aria-hidden="true"><svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17.92 11.62a1 1 0 0 0-.21-.33l-5-5a1 1 0 1 0-1.42 1.42l3.3 3.29H7a1 1 0 0 0 0 2h7.59l-3.3 3.29a1 1 0 1 0 1.42 1.42l5-5a1 1 0 0 0 .21-1.09Z"/></svg></span></a>
</div>

---

### Self-Updating Wails App

Add in-app self-updates to a Wails application from a fresh `wails3 init` through signed release verification and the helper-mode binary swap. Uses GitHub Releases as the update source.

**What you'll learn:**

- How `app.Updater` plugs into a Wails app
- Configuring the GitHub Releases provider
- Publishing releases with `SHA256SUMS` for digest verification
- Adding Ed25519 signing for tamper-resistance
- Customising the default window via CSS, custom HTML, or BYO
- Periodic background checks with `CheckInterval`

**Time to complete:** ~25 minutes

**Best for:** Shipping an updateable desktop app — covers the full release pipeline, not just the API

<div style="text-align: center; margin-top: 1rem;">
<a class="mpress-link-button mpress-link-button-secondary" href="/tutorials/04-self-update-a-wails-app/"><span>Get Started</span><span class="mpress-link-button-icon" aria-hidden="true"><svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M17.92 11.62a1 1 0 0 0-.21-.33l-5-5a1 1 0 1 0-1.42 1.42l3.3 3.29H7a1 1 0 0 0 0 2h7.59l-3.3 3.29a1 1 0 1 0 1.42 1.42l5-5a1 1 0 0 0 .21-1.09Z"/></svg></span></a>
</div>
