// Package flagenv fills a flag.FlagSet from environment variables, then from the command line.
package flagenv

import (
	"errors"
	"flag"
	"fmt"
	"strings"
)

// Env maps flag names to environment variable names.
type Env struct {
	// Prefix starts every variable name. With "ALERTS_", flag foo-bar reads ALERTS_FOO_BAR.
	Prefix string
	// Rename maps a flag name to a variable name without the prefix, such as database-url to DATABASE_URL.
	Rename map[string]string
	// Lookup reads one variable. Use os.LookupEnv in production.
	Lookup func(string) (string, bool)
}

// Parse sets each flag of fs from its variable, then parses args, so the command line wins.
// It appends the variable name to each flag's usage. It joins every bad variable into one error.
func (e Env) Parse(fs *flag.FlagSet, args []string) error {
	var envErr error
	fs.VisitAll(func(f *flag.Flag) {
		name := e.Name(f.Name)
		f.Usage += " (env " + name + ")"
		if v, ok := e.Lookup(name); ok {
			if err := f.Value.Set(v); err != nil {
				envErr = errors.Join(envErr, fmt.Errorf("env %s: %w", name, err))
			}
		}
	})
	if envErr != nil {
		return envErr
	}
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	return nil
}

// Name returns the variable name of flag. Rename wins over Prefix.
func (e Env) Name(flagName string) string {
	if n, ok := e.Rename[flagName]; ok {
		return n
	}
	return e.Prefix + strings.ToUpper(strings.ReplaceAll(flagName, "-", "_"))
}
