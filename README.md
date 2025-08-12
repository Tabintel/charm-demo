<div align="center">
  <img src="media/app 2025-08-11 224755.png" alt="Go Study Notes CLI Application" width="800">
  <h1>✨ Go study notes, a beautiful CLI application</h1>
</div>


I built a beautiful CLI task manager and note-taking app with [Charm](https://charm.land/) and Go.

It's a useful tool for taking notes in your command prompt while developing or learning Go (or any language), specially designed for Go developers.

### Features

- Note-taking with Markdown support
- Task management with progress tracking
- Beautiful terminal UI with smooth animations
- Local storage - your data stays on your machine
- Export notes to TXT, MD, or PDF

### Quick Start

1. Make sure you have [Go](https://golang.org/dl/) installed
2. Clone the GitHub repository

```bash
git clone https://github.com/Tabintel/charm-demo.git
```
3. Install dependencies

```bash
go mody tidy
```

4. Run the Go app

Navigate to the `cmd` directory, and run this command:

```bash
go run main.go
```

-----------------------------------

Basic commands in the CLI app

- `Tab`/`→`/`←`: Switch between tabs
- `n`: New note
- `e`: Export note (TXT/MD/PDF)
- `d`: Delete note
- `Space`: Toggle task completion
- `Esc`: Go back/Quit

Charm components in use:

- Bubble Tea for the TUI framework
- Lip Gloss for beautiful styling
- Bubbles for UI components


Built with ❤️ using [Charm](https://charm.land/)