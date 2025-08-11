<div align="center">
  <img src="media/app 2025-08-11 224755.png" alt="Go Study Notes CLI Application" width="800">
  <h1>✨ Go Study Notes - A Beautiful CLI Application</h1>
</div>

A stunning, interactive command-line interface built with Go and [Charm](https://charm.land/) that showcases modern CLI development with a focus on beauty and usability. This application demonstrates how to create a premium terminal experience with smooth animations, real-time updates, and a polished design.

## 🚀 Features

- 📝 **Elegant Note-Taking** - Beautifully formatted notes with Markdown support
- 🎨 **Rich Terminal UI** - Responsive interface with smooth animations and transitions
- 📂 **Local Storage** - Notes are saved locally in JSON format
- 📤 **Export Capabilities** - Export notes to multiple formats (TXT, MD, PDF)
- 🔍 **Interactive Navigation** - Intuitive keyboard controls for seamless interaction
- 🎯 **Task Management** - Built-in task tracking with progress indicators
- ⚡ **Real-time Updates** - See changes instantly as you type

## 🛠️ Installation

1. Ensure you have [Go 1.21](https://golang.org/dl/) or later installed
2. Clone this repository:
   ```bash
   git clone https://github.com/yourusername/charm-demo.git
   cd charm-demo
   ```
3. Install dependencies:
   ```bash
   go mod tidy
   ```
4. Build and run:
   ```bash
   cd cmd/charm-demo
   go run .
   ```

## 🎮 Usage

### Navigation
- Use `Tab` or arrow keys to switch between tabs
- Press `Esc` to go back or quit

### Notes
- Press `n` to create a new note
- Use arrow keys to select a note
- Press `e` to export a note (TXT, MD, or PDF)
- Press `d` to delete a note

### Tasks
- Mark tasks as complete with `Space`
- Add new tasks by typing in the input field

## 🛠 Technology Stack

- **Language**: [Go 1.21+](https://golang.org/)
- **UI Framework**: [Charm](https://charm.land/)
- **Terminal Styling**: [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- **PDF Generation**: [gofpdf](https://github.com/jung-kurt/gofpdf)
- **Package Management**: Go Modules

## 🏃‍♂️ Running the Application

Start the application with:

```bash
# From the project root
go run cmd/charm-demo/main.go
```

Or build and run:

```bash
# Build the binary
go build -o charm-demo cmd/charm-demo/main.go

# Run the binary
./charm-demo
```

## 🧪 Testing

Run the test suite with:

```bash
go test ./...
```

## 🤝 Contributing

Contributions are welcome! Please follow these steps:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Charm](https://charm.land/) for the amazing CLI libraries
- The Go community for excellent tooling and support

## Showcased Charm Features

- **Bubble Tea** - A powerful Go framework for building terminal applications
- **Lip Gloss** - Style definitions for nice looking terminal UIs
- **Charm Cloud** - User authentication and cloud sync capabilities
- **Interactive Components**:
  - Spinners
  - Progress bars
  - Text input
  - Viewport management

## Project Structure

```
charm-demo/
├── cmd/
│   └── charm-demo/
│       └── main.go    # Main application entry point
├── go.mod            # Go module definition
└── README.md         # This file
```

## License

MIT

---

Built with ❤️ using [Charm](https://charm.land/)
