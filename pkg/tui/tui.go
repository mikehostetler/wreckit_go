package tui

import (
	"io"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Options configures the TUI
type Options struct {
	NoTui     bool
	DebugMode bool
	Output    io.Writer
}

// Program is the TUI program interface
type Program interface {
	Run() (tea.Model, error)
	Send(msg tea.Msg)
	Quit()
}

// Runner represents a TUI runner
type Runner struct {
	program *tea.Program
	options Options
}

// NewRunner creates a new TUI runner
func NewRunner(opts Options) *Runner {
	return &Runner{
		options: opts,
	}
}

// Start starts the TUI
func (r *Runner) Start() error {
	if r.options.NoTui {
		r.program = nil
		return nil
	}

	// Enable mouse cell motion
	model := NewModel()

	if r.options.DebugMode {
		model.debugMode = true
	}

	opts := []tea.ProgramOption{
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	}

	if r.options.Output != nil {
		opts = append(opts, tea.WithOutput(r.options.Output))
	}

	r.program = tea.NewProgram(model, opts...)

	return nil
}

// Run runs the TUI to completion
func (r *Runner) Run() error {
	if r.options.NoTui || r.program == nil {
		return nil
	}

	_, err := r.program.Run()
	return err
}

// Send sends a message to the TUI
func (r *Runner) Send(msg tea.Msg) {
	if r.options.NoTui || r.program == nil {
		return
	}
	r.program.Send(msg)
}

// Quit quits the TUI
func (r *Runner) Quit() {
	if r.options.NoTui || r.program == nil {
		return
	}
	r.program.Quit()
}

// IsNoTui returns true if TUI is disabled
func (r *Runner) IsNoTui() bool {
	return r.options.NoTui
}

// Helper functions for styling

// Styles for use in the TUI
var (
	// Bold style
	Bold = lipgloss.NewStyle().Bold(true)

	// Faint style
	Faint = lipgloss.NewStyle().Faint(true)

	// Color styles
	Red      = lipgloss.NewStyle().Foreground(lipgloss.Color("red"))
	Green    = lipgloss.NewStyle().Foreground(lipgloss.Color("green"))
	Yellow   = lipgloss.NewStyle().Foreground(lipgloss.Color("yellow"))
	Cyan     = lipgloss.NewStyle().Foreground(lipgloss.Color("cyan"))
	Blue     = lipgloss.NewStyle().Foreground(lipgloss.Color("blue"))
	Magenta  = lipgloss.NewStyle().Foreground(lipgloss.Color("magenta"))
	White    = lipgloss.NewStyle().Foreground(lipgloss.Color("white"))
	Dim      = lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
)

// Width returns a style with a fixed width
func Width(n int) lipgloss.Style {
	return lipgloss.NewStyle().Width(n)
}

// Height returns a style with a fixed height
func Height(n int) lipgloss.Style {
	return lipgloss.NewStyle().Height(n)
}

// MaxWidth returns a style with a max width
func MaxWidth(n int) lipgloss.Style {
	return lipgloss.NewStyle().MaxWidth(n)
}

// Padding returns a style with padding
func Padding(top, right, bottom, left int) lipgloss.Style {
	return lipgloss.NewStyle().Padding(top, right, bottom, left)
}

// Margin returns a style with margin
func Margin(top, right, bottom, left int) lipgloss.Style {
	return lipgloss.NewStyle().Margin(top, right, bottom, left)
}

// Border returns a style with a border
func Border(border lipgloss.Border) lipgloss.Style {
	return lipgloss.NewStyle().Border(border)
}

// Foreground returns a style with a foreground color
func Foreground(color lipgloss.Color) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(color)
}

// Background returns a style with a background color
func Background(color lipgloss.Color) lipgloss.Style {
	return lipgloss.NewStyle().Background(color)
}
