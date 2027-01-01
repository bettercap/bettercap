package session

import (
	"fmt"
	"testing"
)

func TestParseCommands(t *testing.T) {
	//commands := ParseCommands("wifi.recon on; asdf; \"asdf;\" asdf")
	t.Run("handles a semicolon as a delimiter", func(t *testing.T) {
		first := "wifi.recon on"
		second := "wifi.ap"
		cmd := fmt.Sprintf("%s; %s", first, second)
		commands := ParseCommands(cmd)
		if l := len(commands); l != 2 {
			t.Fatalf("Expected 2 commands, got %d", l)
		}
		if got := commands[0]; got != first {
			t.Fatalf("expected %s got %s", first, got)
		}
		if got := commands[1]; got != second {
			t.Fatalf("expected %s got %s", second, got)
		}
	})
	t.Run("handles semicolon inside quotes", func(t *testing.T) {
		cmd := "set ticker.commands \"clear; net.show\""
		commands := ParseCommands(cmd)
		if l := len(commands); l != 1 {
			t.Fatalf("expected 1 command, got %d", l)
		}
		// Expect double-quotes stripped
		expected := "set ticker.commands clear; net.show"
		if got := commands[0]; got != expected {
			fmt.Println(got)
			t.Fatalf("expected %s got %s", cmd, got)
		}
	})
	t.Run("handles semicolon inside single quotes", func(t *testing.T) {
		cmd := "set ticker.commands 'clear; net.show'"
		commands := ParseCommands(cmd)
		if l := len(commands); l != 1 {
			t.Fatalf("expected 1 command, got %d", l)
		}
		// Expect double-quotes stripped
		expected := "set ticker.commands clear; net.show"
		if got := commands[0]; got != expected {
			fmt.Println(got)
			t.Fatalf("expected %s got %s", cmd, got)
		}
	})
	t.Run("handles semicolon inside single quotes inside quote", func(t *testing.T) {
		cmd := "set ticker.commands \"'clear; net.show'\""
		commands := ParseCommands(cmd)
		if l := len(commands); l != 1 {
			t.Fatalf("expected 1 command, got %d", l)
		}
		// Expect double-quotes stripped
		expected := "set ticker.commands 'clear; net.show'"
		if got := commands[0]; got != expected {
			fmt.Println(got)
			t.Fatalf("expected %s got %s", cmd, got)
		}
	})
	t.Run("handles semicolon inside quotes inside single quote", func(t *testing.T) {
		cmd := "set ticker.commands '\"clear; net.show\"'"
		commands := ParseCommands(cmd)
		if l := len(commands); l != 1 {
			t.Fatalf("expected 1 command, got %d", l)
		}
		// Expect double-quotes stripped
		expected := "set ticker.commands \"clear; net.show\""
		if got := commands[0]; got != expected {
			fmt.Println(got)
			t.Fatalf("expected %s got %s", cmd, got)
		}
	})
	t.Run("handle mismatching quote", func(t *testing.T) {
		cmd := "set ticker.commands \"clear; echo it's working ?\""
		commands := ParseCommands(cmd)
		if l := len(commands); l != 1 {
			t.Fatalf("expected 1 command, got %d", l)
		}
		// Expect double-quotes stripped
		expected := "set ticker.commands clear; echo it's working ?"
		if got := commands[0]; got != expected {
			fmt.Println(got)
			t.Fatalf("expected %s got %s", cmd, got)
		}
	})
	t.Run("skips comment segments", func(t *testing.T) {
		if commands := ParseCommands("# just a note"); len(commands) != 0 {
			t.Fatalf("expected 0 commands, got %d: %q", len(commands), commands)
		}
		commands := ParseCommands("net.probe on;   # a note; net.recon on")
		expected := []string{"net.probe on", "net.recon on"}
		if len(commands) != len(expected) {
			t.Fatalf("expected %d commands, got %d: %q", len(expected), len(commands), commands)
		}
		for i := range expected {
			if commands[i] != expected[i] {
				t.Fatalf("expected %q got %q", expected[i], commands[i])
			}
		}
	})
	t.Run("keeps a hash that does not start the command", func(t *testing.T) {
		cmd := "set http.proxy.script #not-a-comment.js"
		commands := ParseCommands(cmd)
		if len(commands) != 1 || commands[0] != cmd {
			t.Fatalf("expected [%q] got %q", cmd, commands)
		}
	})
	t.Run("keeps empty quotes inside opposite quotes and literal sentinel text", func(t *testing.T) {
		cases := []struct {
			input string
			want  string
		}{
			{`set foo ""`, `set foo ""`},
			{`set foo ''`, `set foo ""`},
			{`set foo 'a""b'`, `set foo a""b`},
			{`set foo "a''b"`, `set foo a''b`},
			{`set foo "a''b;c"`, `set foo a''b;c`},
			{`set foo <empty>`, `set foo <empty>`},
		}
		for _, tc := range cases {
			commands := ParseCommands(tc.input)
			if len(commands) != 1 || commands[0] != tc.want {
				t.Errorf("ParseCommands(%q) = %q, want [%q]", tc.input, commands, tc.want)
			}
		}
	})
}
