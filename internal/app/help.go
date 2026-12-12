package app

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/CosmicPredator/chibi/internal/config"
	"github.com/CosmicPredator/chibi/internal/output"
	"github.com/alecthomas/kong"
)

// helpPrinter wraps Kong help in Chibi's theme and compact command layout.
func helpPrinter() kong.HelpPrinter {
	palette := helpPalette()
	return func(options kong.HelpOptions, ctx *kong.Context) error {
		var rendered bytes.Buffer
		original := ctx.Stdout
		ctx.Stdout = &rendered
		options.Compact = true
		err := kong.DefaultHelpPrinter(options, ctx)
		ctx.Stdout = original
		if err != nil {
			return err
		}
		return styleHelp(original, rendered.String(), palette)
	}
}

// helpPalette loads theme colors without creating user config directories.
func helpPalette() output.Palette {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return output.Styles(config.DefaultTheme())
	}
	userConfig := filepath.Join(configDir, "chibi")
	cfg, err := config.Load(filepath.Join(userConfig, "config.toml"))
	if err != nil {
		return output.Styles(config.DefaultTheme())
	}
	return output.Styles(cfg.Theme)
}

// styleHelp colors section labels, usage, command names, and explanatory text.
func styleHelp(dst io.Writer, text string, palette output.Palette) error {
	muted := palette.ValueText.Faint(true)
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		switch trimmed {
		case "Flags:", "Commands:", "Arguments:":
			fmt.Fprintln(dst, palette.TableHeader.Render(trimmed))
			continue
		}
		if strings.HasPrefix(line, "Usage:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				fmt.Fprintln(dst, palette.TableHeader.Render(parts[0]+":")+palette.TableID.Bold(true).Render(parts[1]))
				continue
			}
		}
		if strings.HasPrefix(trimmed, "Run \"") {
			fmt.Fprintln(dst, muted.Render(line))
			continue
		}
		if trimmed == "" {
			fmt.Fprintln(dst)
			continue
		}
		indent := line[:len(line)-len(strings.TrimLeft(line, " "))]
		content := strings.TrimLeft(line, " ")
		if split := strings.Index(content, "  "); split > 0 {
			label, description := content[:split], strings.TrimLeft(content[split:], " ")
			fmt.Fprintln(dst, palette.Label.Render(indent+label)+strings.Repeat(" ", len(content[split:])-len(description))+palette.ValueText.Render(description))
			continue
		}
		fmt.Fprintln(dst, palette.ValueText.Render(line))
	}
	return nil
}
