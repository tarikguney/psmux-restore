package psmux

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Client wraps execution of psmux/pmux/tmux commands.
type Client struct {
	binary string
}

// candidates in priority order.
var candidates = []string{"psmux", "pmux", "tmux"}

// NewClient detects the multiplexer binary on PATH.
func NewClient() (*Client, error) {
	for _, name := range candidates {
		path, err := exec.LookPath(name)
		if err == nil {
			return &Client{binary: path}, nil
		}
	}
	return nil, fmt.Errorf("no terminal multiplexer found on PATH (tried %s)", strings.Join(candidates, ", "))
}

// BinaryName returns which binary was detected.
func (c *Client) BinaryName() string {
	return c.binary
}

// Run executes a psmux command with the given arguments and returns stdout.
func (c *Client) Run(args ...string) (string, error) {
	cmd := exec.Command(c.binary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w\nstderr: %s", c.binary, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimRight(stdout.String(), "\r\n"), nil
}
