//go:build !windows

package session

import "github.com/bettercap/readline"

func configureReadline(*readline.Config) {}
