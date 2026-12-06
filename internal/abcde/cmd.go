package abcde

import (
	"os/exec"
	"strings"
)

func Command(device string, tracks string) *exec.Cmd {
	options := []string{
		"-N", "-o", "flac", "-p", "-d", device,
	}
	options = append(options, strings.Split(tracks, " ")...)
	return exec.Command("abcde", options...)
}
