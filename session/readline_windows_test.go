package session

import (
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"

	"github.com/bettercap/readline"
	"golang.org/x/sys/windows"
)

func TestReadlineConsole(t *testing.T) {
	// Never change the developer's console. CI also runs with redirected stdio.
	if os.Getenv("BETTERCAP_TEST_CONSOLE") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestReadlineConsole$", "-test.timeout=20s")
		cmd.Env = append(os.Environ(), "BETTERCAP_TEST_CONSOLE=1")
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE, HideWindow: true}
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("private console: %v\n%s", err, output)
		}
		return
	}

	open := func(name string) windows.Handle {
		t.Helper()
		f, err := os.OpenFile(name, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return windows.Handle(f.Fd())
	}
	mode := func(h windows.Handle) uint32 {
		t.Helper()
		var flags uint32
		if err := windows.GetConsoleMode(h, &flags); err != nil {
			t.Fatal(err)
		}
		return flags
	}

	in, out := open("CONIN$"), open("CONOUT$")
	beforeIn, beforeOut := mode(in), mode(out)
	cfg := &readline.Config{
		Stdin:        io.NopCloser(strings.NewReader("ac\x1b[Db\r\x1b[A\r")),
		Stdout:       io.Discard,
		FuncGetWidth: func() int { return 80 },
	}
	configureConsole(cfg, in, out)
	if cfg.FuncMakeRaw == nil {
		t.Fatal("console not detected")
	}
	if err := cfg.FuncMakeRaw(); err != nil {
		t.Fatal(err)
	}
	if mode(in)&windows.ENABLE_VIRTUAL_TERMINAL_INPUT == 0 || mode(in)&(windows.ENABLE_LINE_INPUT|windows.ENABLE_ECHO_INPUT) != 0 ||
		mode(out)&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING == 0 {
		t.Fatal("expected raw input and VT processing")
	}
	if err := cfg.FuncExitRaw(); err != nil {
		t.Fatal(err)
	}

	rl, err := readline.NewEx(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer rl.Close()
	for _, operation := range []string{"cursor left", "history up"} {
		if line, err := rl.Readline(); err != nil || line != "abc" {
			t.Fatalf("%s: got %q, %v", operation, line, err)
		}
		if mode(in) != beforeIn || mode(out) != beforeOut {
			t.Fatal("readline did not restore console modes")
		}
	}
}

func TestReadlineRedirected(t *testing.T) {
	cfg := &readline.Config{}
	configureConsole(cfg, windows.InvalidHandle, windows.InvalidHandle)
	if cfg.FuncMakeRaw != nil || cfg.FuncExitRaw != nil {
		t.Fatal("redirected streams should keep the default hooks")
	}
}
