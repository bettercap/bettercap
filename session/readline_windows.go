package session

import (
	"errors"

	"github.com/bettercap/readline"
	"golang.org/x/sys/windows"
)

func configureReadline(cfg *readline.Config) {
	configureConsole(cfg, windows.Stdin, windows.Stdout)
}

// Native consoles need VT input for navigation keys and VT output for
// readline's cursor movement. Keep the existing defaults for pipes and PTYs.
func configureConsole(cfg *readline.Config, in, out windows.Handle) {
	var input, output uint32
	if windows.GetConsoleMode(in, &input) != nil || windows.GetConsoleMode(out, &output) != nil {
		return
	}

	var active bool
	cfg.FuncMakeRaw = func() error {
		if active {
			return nil
		}
		if err := windows.GetConsoleMode(in, &input); err != nil {
			return err
		}
		if err := windows.GetConsoleMode(out, &output); err != nil {
			return err
		}
		raw := input &^ (windows.ENABLE_ECHO_INPUT | windows.ENABLE_LINE_INPUT | windows.ENABLE_PROCESSED_INPUT)
		if err := windows.SetConsoleMode(in, raw|windows.ENABLE_VIRTUAL_TERMINAL_INPUT); err != nil {
			// Older consoles may support only the original raw input mode.
			if err := windows.SetConsoleMode(in, raw); err != nil {
				return err
			}
		}
		vtOutput := output | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
		if err := windows.SetConsoleMode(out, vtOutput); err != nil && !errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			return errors.Join(err, windows.SetConsoleMode(in, input))
		}
		active = true
		return nil
	}
	cfg.FuncExitRaw = func() error {
		if !active {
			return nil
		}
		active = false
		return errors.Join(windows.SetConsoleMode(in, input), windows.SetConsoleMode(out, output))
	}
}
