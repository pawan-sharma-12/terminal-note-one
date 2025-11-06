package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type item struct {
	title, desc string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

type model struct{
	textInput textinput.Model
	textInputHidden bool
	currentFile *os.File
	noteTextArea    textarea.Model
	list list.Model
	showingList bool
	
}
var (
	vaultDir string
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	docStyle = lipgloss.NewStyle().Margin(1, 2)
)
func init(){
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error getting user home directory:", err)
		os.Exit(1)
	}
	vaultDir = fmt.Sprintf("%s/.terminal-note-one", homeDir)
}
func (m model) Init() tea.Cmd {
    // Just return `nil`, which means "no I/O right now, please."
    return nil
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
    switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v-10)

    // Is it a key press?
    case tea.KeyMsg:

        // Cool, what was the actual key pressed?
        switch msg.String() {

        // These keys should exit the program.
        case "ctrl+c", "q":
            return m, tea.Quit
		case "ctrl+n":
			m.textInputHidden = false
			m.textInput.Focus()
            return m, nil
		case "ctrl+d":
			//delete the selected file
			if m.showingList{
				item, ok:= m.list.SelectedItem().(item)
				if ok{
					filepath := fmt.Sprintf("%s/%s", vaultDir, item.title)
					if err := os.Remove(filepath); err != nil {
						log.Printf("Failed to delete file: %v", err)
					} else {
						newItems := listFiles()	
						m.list.SetItems(newItems)
					}	
				}
			}
			return m, nil
		case "esc" :
			if !m.textInputHidden {
				m.textInputHidden = true
				m.textInput.SetValue("")
			}
			if m.currentFile != nil {
				m.noteTextArea.SetValue("")
				m.currentFile = nil
			}
			if m.showingList {
				if m.list.FilterState() == list.Filtering {
					break
				} 
				m.showingList = false
			}
			return m,nil
		case "ctrl+l":
			m.showingList = true
			newItems := listFiles()
			m.list.SetItems(newItems)
			return m, nil
		case "ctrl+s":
			if m.currentFile == nil {
				break 
			}
			if err := m.currentFile.Truncate(0); err != nil {
				log.Fatalf("Failed to truncate file(can not save the file): %v", err)
				return m, nil
			}
			if _, err := m.currentFile.Seek(0, 0); err != nil {
				log.Fatalf("Failed to seek file(can not save the file): %v", err)
				return m, nil
			}
			if _, err := m.currentFile.WriteString(m.noteTextArea.Value()); err != nil {	
				log.Fatalf("Failed to write to file(can not save the file): %v", err)
				return m, nil
			}
			if  err := m.currentFile.Close(); err != nil {
				log.Fatalf("Failed to close file: %v", err)
				return m, nil
			}
			m.currentFile = nil
			m.noteTextArea.SetValue("")
			return m, nil
		case "enter":
			if !m.textInputHidden{

			filename := m.textInput.Value()
			if filename != "" {
				filepath := fmt.Sprintf("%s/%s.md", vaultDir, filename)
				if _, err := os.Stat(filepath); err == nil {
						return m, nil
				}
				file, err := os.Create(filepath)
				if err != nil {
					log.Fatal(err)
				}
				m.currentFile = file
				m.textInputHidden = true
				m.textInput.SetValue("")

				}
				return m, nil
			}
			if m.showingList{
				item, ok:= m.list.SelectedItem().(item)
				if ok{
					filepath := fmt.Sprintf("%s/%s", vaultDir, item.title)
					content, err := os.ReadFile(filepath)
					if err != nil {
						log.Printf("Failed to read file: %v", err)
					}
					m.noteTextArea.SetValue(string(content))
					f, err := os.OpenFile(filepath, os.O_RDWR, 0644)
					if err != nil {
						log.Printf("Failed to open file: %v", err)
					}
					m.currentFile = f
					m.showingList = false
					if f.Close() != nil {
						log.Printf("Failed to close file: %v", err)
					}

				}
				return m, nil

			}
		}
		}
	
	
	
		if !m.textInputHidden {
			m.textInput, cmd = m.textInput.Update(msg)
		}  else if m.currentFile != nil {
			m.noteTextArea, cmd = m.noteTextArea.Update(msg)
		}
		if m.showingList {
			m.list, cmd = m.list.Update(msg)
		}
		return m, cmd
	}


func (m model) View() string {
	var style = lipgloss.NewStyle().
    Bold(true).
    Foreground(lipgloss.Color("16")).
    Background(lipgloss.Color("205")).
    PaddingLeft(2).
	PaddingRight(2)

	header := style.Render("Welcome to Terminal-Note-One 🧠")
	helpStyle := lipgloss.NewStyle().
	PaddingLeft(2).PaddingRight(2).
	PaddingTop(2).
	Background(lipgloss.Color("189"))
	help := "1)CTRL+N :  create a new note  2)CTRL+L : list notes  3)ESC : back   4)CTRL+C or q : quit\n\n"
	help = helpStyle.Render(help)
	view := ""
	if !m.textInputHidden  {
		view = m.textInput.View()
	} 
	if m.currentFile != nil {
		view =  m.noteTextArea.View()	
	}
	if m.showingList {	
		view = m.list.View()
	}
	return fmt.Sprintf("\n%s\n\n%s\n\n%s\n", header, view, help)
}
func initializeModel() model{
	//list
	noteLists := listFiles()
	finalList := list.New(noteLists, list.NewDefaultDelegate(), 0, 0)
	finalList.SetShowTitle(true)
	finalList.Title = "All Notes 📒"
	finalList.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("16")).
		Background(lipgloss.Color("254")).
		Padding(0, 1)
	//textArea 
	ta := textarea.New()
	ta.Placeholder = "Write your note here..."
	ta.Focus()

	ta.Prompt = "┃ "
	ta.CharLimit = 400

	ta.SetWidth(30)
	ta.SetHeight(5)
	ta.Cursor.Style = cursorStyle
	//file creation and checking errors
	// Ensure the vault directory exists
	err := os.MkdirAll(vaultDir, 0750)
	if err != nil {
		log.Fatalf("Failed to create vault directory: %v", err)
	}

	//initialize text input
	ti := textinput.New()
	ti.Placeholder = "Title of the Note ..."
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 50
	ti.Cursor.Style = cursorStyle
	ti.PromptStyle = cursorStyle
	ti.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	return model{
		textInput: ti,
		textInputHidden : true,
		noteTextArea: ta,
		list: finalList,
	}

}
func main() {
	p := tea.NewProgram(initializeModel())
	if _, err := p.Run() ; err != nil {
		fmt.Println("Error starting program:", err)
		os.Exit(1)
	}
}

func listFiles () []list.Item{
	items := make([]list.Item, 0)
	files, err := os.ReadDir(vaultDir)
	if err	 != nil {
		log.Fatalf("Failed to read vault directory: %v", err)
	}
	for _, file := range files {
		if !file.IsDir() {
			info, err := file.Info()
			if err != nil {	
				log.Printf("Failed to get file info: %v", err)
				continue
			}
			modTime := info.ModTime().Format("2006-01-02 15:04:05")
			items = append(items, item{title: file.Name(), desc: fmt.Sprintf("Last modified: %s", modTime)})
		}
	}
	return items
}