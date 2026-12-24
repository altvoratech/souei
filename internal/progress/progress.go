// Package progress animates the steps of a scan in the terminal.
package progress

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/term"
)

// Progress shows the current step. Same terminal palette and animation as trad. Only the renderer writes to stderr.
type Progress struct {
	mu             sync.Mutex
	phase          string
	current, total int
	stopRender     func()
}

// Start returns nil when stderr is not a terminal. Every method accepts a nil receiver.
func Start(project string) *Progress {
	fd := int(os.Stderr.Fd())
	if !term.IsTerminal(fd) || os.Getenv("TERM") == "dumb" {
		return nil
	}
	project = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, project)
	start := time.Now()
	stop, done := make(chan struct{}), make(chan struct{})
	p := &Progress{phase: "Inventariando"}
	p.stopRender = sync.OnceFunc(func() {
		close(stop)
		<-done
		fmt.Fprint(os.Stderr, "\r\x1b[2K")
	})
	go func() {
		defer close(done)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
		color := os.Getenv("NO_COLOR") == ""
		for frame := 0; ; frame++ {
			p.mu.Lock()
			phase, current, total := p.phase, p.current, p.total
			p.mu.Unlock()
			width, _, _ := term.GetSize(fd)
			if width < 1 {
				width = 80
			}
			left := width - 1
			var line strings.Builder
			add := func(style, text string) {
				if left <= 0 {
					return
				}
				runes := []rune(text)
				if len(runes) > left {
					runes = append(runes[:left-1], '…')
				}
				left -= len(runes)
				if color && style != "" {
					line.WriteString("\x1b[" + style + "m" + string(runes) + "\x1b[0m")
					return
				}
				line.WriteString(string(runes))
			}
			add("1;36", string(frames[frame%len(frames)]))
			add("", " "+phase)
			if total > 0 {
				add("1;35", fmt.Sprintf(" %d/%d", current, total))
			}
			add("", " · ")
			add("33", time.Since(start).Truncate(time.Second).String())
			add("", " · "+project)
			fmt.Fprintf(os.Stderr, "\r\x1b[2K%s", line.String())
			select {
			case <-stop:
				return
			case <-ticker.C:
			}
		}
	}()
	return p
}

// Update changes the step shown. A zero total hides the counter.
func (p *Progress) Update(phase string, current, total int) {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.phase, p.current, p.total = phase, current, total
	p.mu.Unlock()
}

// Stop clears the line and waits for the renderer.
func (p *Progress) Stop() {
	if p != nil {
		p.stopRender()
	}
}
