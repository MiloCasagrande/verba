package cli

import "testing"

func TestSubcommandsRegistered(t *testing.T) {
	commands := []string{"extract", "init", "merge", "check", "compile"}
	for _, name := range commands {
		cmd, _, err := rootCmd.Find([]string{name})
		if err != nil || cmd == nil || cmd.Name() != name {
			t.Errorf("expected subcommand %q to be registered", name)
		}
	}
}
