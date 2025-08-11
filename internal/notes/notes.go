package notes

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jung-kurt/gofpdf"
)

type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NoteManager manages notes in a directory
type NoteManager struct {
	dir string
}

// Export formats supported by the note manager
const (
	FormatTXT = "txt"
	FormatMD  = "md"
	FormatPDF = "pdf"
)

func NewNoteManager() (*NoteManager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	notesDir := filepath.Join(homeDir, ".charm-demo", "notes")
	if err := os.MkdirAll(notesDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create notes directory: %w", err)
	}

	return &NoteManager{dir: notesDir}, nil
}

func (m *NoteManager) Save(note *Note) error {
	if note == nil {
		return fmt.Errorf("cannot save nil note")
	}

	if note.ID == "" {
		note.ID = uuid.New().String()
	}

	if note.CreatedAt.IsZero() {
		note.CreatedAt = time.Now()
	}
	note.UpdatedAt = time.Now()

	filePath := filepath.Join(m.dir, note.ID+".json")
	data, err := json.MarshalIndent(note, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal note: %w", err)
	}

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Debug: Print the path where we're trying to save
	fmt.Printf("Saving note to: %s\n", filePath)
	fmt.Printf("Note content: %+v\n", note)

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to save note: %w", err)
	}

	// Verify the file was created
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("failed to verify note was saved: %w", err)
	}

	return nil
}

func (m *NoteManager) List() ([]*Note, error) {
	dir := m.dir
	if dir == "" {
		dir = "(empty)"
	}
	fmt.Printf("Looking for notes in directory: %s\n", dir)

	pattern := filepath.Join(dir, "*.json")
	files, err := filepath.Glob(pattern)
	if err != nil {
		fmt.Printf("Error finding note files: %v\n", err)
		return nil, fmt.Errorf("failed to list notes: %w", err)
	}

	fmt.Printf("Found %d note files: %v\n", len(files), files)

	var notes []*Note
	for i, file := range files {
		fmt.Printf("Loading note %d from: %s\n", i+1, file)
		
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Printf("Error reading file %s: %v\n", file, err)
			continue
		}

		var note Note
		if err := json.Unmarshal(data, &note); err != nil {
			fmt.Printf("Error parsing note from %s: %v\n", file, err)
			continue
		}
		notes = append(notes, &note)
	}

	fmt.Printf("Successfully loaded %d notes\n", len(notes))
	return notes, nil
}

func (m *NoteManager) Get(id string) (*Note, error) {
	filePath := filepath.Join(m.dir, id+".json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read note: %w", err)
	}

	var note Note
	if err := json.Unmarshal(data, &note); err != nil {
		return nil, fmt.Errorf("failed to parse note: %w", err)
	}

	return &note, nil
}

func (m *NoteManager) Delete(id string) error {
	path := filepath.Join(m.dir, id+".json")
	return os.Remove(path)
}

// ExportToTXT exports a note to a text file
func (m *NoteManager) ExportToTXT(note *Note, outputPath string) error {
	content := fmt.Sprintf("%s\n%s\n\n%s", 
		note.Title,
		strings.Repeat("=", len(note.Title)),
		note.Content)
	
	return os.WriteFile(outputPath, []byte(content), 0644)
}

func (m *NoteManager) ExportToMD(note *Note, outputPath string) error {
	content := fmt.Sprintf("# %s\n\n%s", note.Title, note.Content)
	return os.WriteFile(outputPath, []byte(content), 0644)
}

func (m *NoteManager) ExportToPDF(note *Note, outputPath string) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Set font for title
	pdf.SetFont("Arial", "B", 16)
	// Title
	pdf.Cell(40, 10, note.Title)
	pdf.Ln(12)

	// Date
	pdf.SetFont("Arial", "", 10)
	pdf.Cell(40, 10, "Created: "+note.CreatedAt.Format("2006-01-02 15:04"))
	pdf.Ln(10)

	// Content
	pdf.SetFont("Arial", "", 12)
	pdf.MultiCell(0, 10, note.Content, "", "", false)

	return pdf.OutputFileAndClose(outputPath)
}

// Export exports a note to the specified format
func (m *NoteManager) Export(note *Note, format, outputPath string) error {
	switch strings.ToLower(format) {
	case FormatTXT:
		return m.ExportToTXT(note, outputPath)
	case FormatMD:
		return m.ExportToMD(note, outputPath)
	case FormatPDF:
		return m.ExportToPDF(note, outputPath)
	default:
		return fmt.Errorf("unsupported export format: %s", format)
	}
}
