package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.design/x/clipboard"

	"config"

	"github.com/hugolgst/rich-go/client"
)

const (
	APP_NAME           = "discord-rpc-tui"
	DEFAULT_FILE_PERMS = 0751
)

type viewState int

const (
	menuView viewState = iota
	createView
	editView
	statusView
	errorView
	endView //possibly worthless
)

type status struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	DcImage     []dcImage `json:"image"`
}

type dcImage struct {
	Description string `json:"description"`
	Url         string `json:"url"`
}

type model struct {
	statuses       []status
	state          viewState
	settings       []setting
	cursor         int
	selected       string
	editing        bool   //if user is typing in
	textInput      string //what user typed into the edited field
	cfg            *config.Loader
	terminalWidth  int
	terminalHeight int
}

type setting struct {
	name     string
	value    string
	editable bool //Text input
}

var defaultSettings = []setting{
	{name: "Name", value: "", editable: true},
	{name: "Description", value: "", editable: true},
	{name: "Image 1 URL", value: "", editable: true},
	{name: "Image 1 Description", value: "", editable: true},
	{name: "Image 2 URL", value: "", editable: true},
	{name: "Image 2 Description", value: "", editable: true},
	//{name: "Timestamp (unused)", value: "Show", editable: false},
}

/*
Helper function for reseting user input when discarded

Creates a fresh copy of defaultSettings
*/
func resetSettings() []setting {
	settings := make([]setting, len(defaultSettings))
	copy(settings, defaultSettings)

	return settings
}

func sanitizeInput(input string) string {
	output := strings.TrimFunc(input, func(r rune) bool {
		return r < 32 // anything below 32 is a control character that cannot be displayed etc.
	})

	return output
}

var dcStatuses []status

func initConfig() *config.Loader {
	cfg := config.NewLoader(APP_NAME, "config.json", DEFAULT_FILE_PERMS)

	wasCreated, err := cfg.Load(&dcStatuses)
	if err != nil {
		panic(err)
	}

	if wasCreated {
		firstData := []status{
			{
				Name:        "discord rpc tui test",
				Description: "It works!",
				DcImage: []dcImage{
					{
						Description: "happy catto :3",
						Url:         "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcTdAqh1KdVIJDQDs2najNIOr-qt8oPjRwjtyA&s",
					},
					{
						Description: "yes sir :3",
						Url:         "https://preview.redd.it/i-dont-really-think-this-is-miku-v0-hrxcund1uuze1.jpeg?width=1080&crop=smart&auto=webp&s=64be99389203e4e021a7a3a05c3e27543e11d807",
					},
				},
			},
		}

		if err := cfg.Save(firstData); err != nil {
			panic(err)
		}

		dcStatuses = firstData

	}

	return cfg
}

func initialModel(cfg *config.Loader) model {
	return model{
		statuses: dcStatuses,
		state:    menuView,
		cursor:   0,
		settings: resetSettings(),
		cfg:      cfg,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {
		case menuView:
			return m.updateMenu(msg)
		case createView, editView:
			return m.updateSettingsView(msg)
		case statusView:
			return m.updateStatusView(msg)
		case endView:
			//for "press any key to exit"
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.terminalWidth = msg.Width
		m.terminalHeight = msg.Height
		return m, nil
	}
	return m, nil
}

func (m model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	//to quit!
	case "ctrl+c", "q", "esc":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		} else {
			m.cursor = len(m.statuses) - 1
		}

	case "down", "j":
		if m.cursor < len(m.statuses)-1 {
			m.cursor++
		} else {
			m.cursor = 0
		}

	case "enter":
		selectedStatus := m.statuses[m.cursor]

		m.selected = selectedStatus.Name

		if err := client.Login("1445349181614067742"); err != nil {
			errText := fmt.Sprintf("Failed to connect to RPC service: %v", err)
			panic(errText)
		}

		activity := client.Activity{
			Details: selectedStatus.Name,
			State:   selectedStatus.Description,
		}

		dcImagesLength := len(selectedStatus.DcImage)

		if dcImagesLength != 0 {
			activity.LargeImage = selectedStatus.DcImage[0].Url
			desc := selectedStatus.DcImage[0].Description
			if desc != "" {
				activity.LargeText = desc
			}
			if dcImagesLength > 1 {
				activity.SmallImage = selectedStatus.DcImage[1].Url
				desc := selectedStatus.DcImage[1].Description
				if desc != "" {
					activity.SmallText = desc
				}
			}
		}

		if err := client.SetActivity(activity); err != nil {
			errText := fmt.Sprintf("Failed to set RPC activity: %v", err)
			panic(errText)
		}

		m.state = statusView
		return m, nil

	case "c":
		m.selected = "create"
		m.cursor = 0
		m.state = createView
		return m, nil

	case "e":
		selectedStatus := m.statuses[m.cursor]
		m.selected = selectedStatus.Name

		m.settings[0].value = selectedStatus.Name
		m.settings[1].value = selectedStatus.Description

		arrayLength := len(selectedStatus.DcImage)

		if arrayLength >= 1 {
			m.settings[2].value = selectedStatus.DcImage[0].Url
			m.settings[3].value = selectedStatus.DcImage[0].Description
		}
		if arrayLength >= 2 {
			m.settings[4].value = selectedStatus.DcImage[1].Url
			m.settings[5].value = selectedStatus.DcImage[1].Description
		}

		m.cursor = 0
		m.state = editView
		return m, nil

	case "delete", "backspace":
		if len(m.statuses) == 0 {
			return m, nil
		}

		//removes the selected status from memory
		m.statuses = append(m.statuses[:m.cursor], m.statuses[m.cursor+1:]...)

		if err := m.cfg.Save(m.statuses); err != nil {
			panic(err)
		}

		if m.cursor != 0 { //so that the cursor don't go into negatives (disappear)
			m.cursor -= 1
		}

		return m, nil
		/*default: //just for testing, to know how is the key called in bubbletea
		panic(msg.String())
		*/

	}

	return m, nil
}

func (m model) updateSettingsView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.editing {
		switch msg.String() {
		case "enter":
			m.settings[m.cursor].value = m.textInput
			m.editing = false
			m.textInput = ""
			return m, nil
		case "ctrl+v":
			pastedText := clipboard.Read(clipboard.FmtText)
			m.textInput += string(pastedText)
			return m, nil
		case "esc":
			m.editing = false
			m.textInput = ""
			return m, nil
		case "backspace":
			if len(m.textInput) > 0 {
				//rune is for proper UTF-8 charset support
				runes := []rune(m.textInput)
				m.textInput = string(runes[:len(runes)-1])
			}
		default:
			runes := []rune(msg.String())
			if len(runes) == 1 {
				m.textInput += msg.String()
			}
		}
		return m, nil

	}

	switch msg.String() {
	case "ctrl+c", "q", "esc":
		m.cursor = 0

		m.settings = resetSettings()

		m.state = menuView
		return m, nil

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		} else {
			m.cursor = len(m.settings) - 1
		}
	case "down", "j":
		if m.cursor < len(m.settings)-1 {
			m.cursor++
		} else {
			m.cursor = 0
		}

	case "enter", "space":
		if m.settings[m.cursor].editable {
			m.editing = true
			m.textInput = m.settings[m.cursor].value
			return m, nil
		}

		switch m.cursor {
		case 6: //if it was a choice with 2 options
			if m.settings[6].value == "Show" {
				m.settings[6].value = "Don't show"
			} else {
				m.settings[6].value = "Show"
			}
		}
	case "s":
		//if there's no name, don't do anything
		if m.settings[0].value == "" {
			break
		}

		if m.state == createView { //if we're CREATING a new status
			statusToAppend := status{
				Name:        m.settings[0].value,
				Description: m.settings[1].value,
				DcImage:     []dcImage{},
			}

			firstImage := sanitizeInput(m.settings[2].value)
			firstImageText := sanitizeInput(m.settings[3].value)
			secondImage := sanitizeInput(m.settings[4].value)
			secondImageText := sanitizeInput(m.settings[5].value)

			if firstImage != "" {
				statusToAppend.DcImage = append(statusToAppend.DcImage, dcImage{
					Url:         firstImage,
					Description: firstImageText,
				})
			}

			if secondImage != "" {
				statusToAppend.DcImage = append(statusToAppend.DcImage, dcImage{
					Url:         secondImage,
					Description: secondImageText,
				})
			}

			m.statuses = append(m.statuses, statusToAppend)
		} else { //if we're EDITING a status
			var indexOfSelectedStatus int
			for i, status := range m.statuses {
				if status.Name == m.selected {
					indexOfSelectedStatus = i
					break
				}
			}

			m.statuses[indexOfSelectedStatus] = status{
				Name:        sanitizeInput(m.settings[0].value),
				Description: sanitizeInput(m.settings[1].value),
				DcImage: []dcImage{
					{
						Url:         sanitizeInput(m.settings[2].value),
						Description: sanitizeInput(m.settings[3].value),
					},
					{
						Url:         sanitizeInput(m.settings[4].value),
						Description: sanitizeInput(m.settings[5].value),
					},
				},
			}
		}

		if err := m.cfg.Save(m.statuses); err != nil {
			panic(err)
		}

		m.cursor = 0
		m.settings = resetSettings()
		m.state = menuView
		return m, nil

	}

	return m, nil
}

func (m model) updateStatusView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q", "esc": //mby make it so that q is to exit the program and esc is to go back

		client.Logout()

		m.state = menuView
		return m, nil
	}

	return m, nil
}

func (m model) View() string {
	switch m.state {
	case menuView:
		return m.viewMenu()
	case createView, editView:
		return m.viewSettings()
	case statusView:
		return m.viewStatusView()
	case endView:
		return m.viewEndView()
	}
	return ""
}

func (m model) viewMenu() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Padding(1, 2)

	choiceStyle := lipgloss.NewStyle().
		Padding(0, 2)

	selectedStyle := lipgloss.NewStyle().
		Bold(true).
		Padding(0, 2)

	descStyle := lipgloss.NewStyle().
		Padding(0, 4)

	scrollStyle := lipgloss.NewStyle().
		Bold(true).
		Padding(0, ((m.terminalWidth / 2 / 2) - 3)) //half of the ──── lines

	footerStyle := lipgloss.NewStyle().
		Bold(true).
		Padding(1, 2)

	requiredHeightForSetText := 7

	if m.terminalHeight < (requiredHeightForSetText + 3) { //space needed for at least one status
		s := titleStyle.Render("YOUR TERMINAL WINDOW IS TOO SMALL!")
		return s
	} //now to create that arrow thingy to allow to scroll :)

	s := titleStyle.Render("TUI for Discord Rich Presence") + "\n\n"

	statusesCount := len(m.statuses)
	howManyStatusesCanCurrentlyFit := (m.terminalHeight - requiredHeightForSetText) / 3 //counting if the status always has a name, description and new line

	currentPage := (m.cursor) / howManyStatusesCanCurrentlyFit
	startIndex := currentPage * howManyStatusesCanCurrentlyFit
	endIndex := min((currentPage+1)*howManyStatusesCanCurrentlyFit, statusesCount)

	statusesToRender := m.statuses[startIndex:endIndex]

	for i, status := range statusesToRender {
		index := i + startIndex

		cursor := " "
		if m.cursor == index {
			cursor = ">"
			s += selectedStyle.Render(fmt.Sprintf("%s %d. %s", cursor, index+1, status.Name)) + "\n"
		} else {
			s += choiceStyle.Render(fmt.Sprintf("%s %d. %s", cursor, index+1, status.Name)) + "\n"
		}

		if status.Description != "" {
			s += descStyle.Render(fmt.Sprintf("   └─ %s", status.Description)) + "\n"
		}
		s += "\n"
	}

	if endIndex < statusesCount { //check if it will fit into the terminal, if not, render the arrows
		s += scrollStyle.Render("⌄⌄⌄")
	}

	//s += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Render("────────────────────────────────────────")
	lines := ""
	for range m.terminalWidth / 2 {
		lines += "─"
	}
	s += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Render(lines)
	s += footerStyle.Render("C to create new | E to edit | Del/Backspace to delete") //55 characters, mby make it so that it has to be at least 55 characters long, nebo nvm dpč xdd

	//s += footerStyle.Render(fmt.Sprintf("\n\t width: %d; height: %d", width, height))

	return s
}

func (m model) viewSettings() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Padding(1, 2)

	settingStyle := lipgloss.NewStyle().
		Padding(0, 2)

	selectedStyle := lipgloss.NewStyle().
		Bold(true).
		Padding(0, 2)

	valueStyle := lipgloss.NewStyle().
		Padding(0, 1)

	editingStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("235")).
		Padding(0, 1)

	scrollStyle := lipgloss.NewStyle().
		Bold(true).
		Padding(0, ((m.terminalWidth / 2 / 2) - 3)) //half of the ──── lines for the scrolling arrows

	footerStyle := lipgloss.NewStyle().
		Bold(true).
		Padding(1, 2)

	requiredHeightForSetText := 7

	if m.terminalHeight < (requiredHeightForSetText + 1) { //space needed for at least one setting
		s := titleStyle.Render("YOUR TERMINAL WINDOW IS TOO SMALL!")
		return s
	}

	var titleText string

	if m.selected == "create" {
		titleText = "Create Settings"
	} else {
		titleText = fmt.Sprintf(`Edit Settings for "%s"`, m.selected)
	}

	s := titleStyle.Render(titleText) + "\n\n"

	settingsCount := len(m.settings)
	howManySettingsCanCurrentlyFit := (m.terminalHeight - requiredHeightForSetText) / 2 // / 1 counting if the settings always has only one line

	currentPage := (m.cursor) / howManySettingsCanCurrentlyFit
	startIndex := currentPage * howManySettingsCanCurrentlyFit
	endIndex := min((currentPage+1)*howManySettingsCanCurrentlyFit, settingsCount)

	settingsToRender := m.settings[startIndex:endIndex]

	for i, setting := range settingsToRender {
		index := i + startIndex

		cursor := " "
		if m.cursor == index {
			cursor = ">"
			// If we're editing this field, show the input
			if m.editing && setting.editable {
				s += selectedStyle.Render(fmt.Sprintf("%s %s:", cursor, setting.name)) +
					editingStyle.Render(m.textInput+"█") + "\n\n"
			} else {
				s += selectedStyle.Render(fmt.Sprintf("%s %s:", cursor, setting.name)) +
					valueStyle.Render(setting.value)
				s += "\n\n"
			}
		} else {
			line := fmt.Sprintf("%s %s: %s", cursor, setting.name, setting.value)
			s += settingStyle.Render(line) + "\n\n"
		}
	}

	if endIndex < settingsCount { //check if it will fit into the terminal, if not, render the arrows
		s += scrollStyle.Render("⌄⌄⌄")
	}

	lines := ""
	for range m.terminalWidth / 2 {
		lines += "─"
	}

	s += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("gray")).Render(lines)

	if m.editing {
		s += footerStyle.Render("Enter: Save | Esc: Cancel | Type to edit")
	} else {
		s += footerStyle.Render("Enter/Space: Toggle/Edit | S: Save and return | Q/Esc: Back to menu")
	}

	return s
}

func (m model) viewStatusView() string {
	return fmt.Sprintf(`Currently showing status "%s"!`, m.selected)
}

func (m model) viewEndView() string {
	return ""
}

func main() {
	cfg := initConfig()

	if err := clipboard.Init(); err != nil {
		fmt.Printf("Error while initializing clipboard: %v", err)
	}

	p := tea.NewProgram(initialModel(cfg))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running the TUI: %v", err)
		os.Exit(1)
	}

	defer client.Logout()
}
