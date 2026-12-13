// Package output renders themed, terminal-aware Chibi command results.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/CosmicPredator/chibi/internal/config"
	"github.com/CosmicPredator/chibi/internal/state"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"
)

// Palette holds semantic Lip Gloss styles shared by command output.
type Palette struct {
	Label, OK, Warn, Bad                                           lipgloss.Style // General labels, success, warnings, and errors.
	TableHeader, TableID, TableFormat, TableMetric, TableRepeating lipgloss.Style // Semantic list and search columns.
	KeyText, ValueText, Spinner                                    lipgloss.Style // Detail labels, detail values, and progress indicators.
	JSON                                                           bool           // Suppresses styled output in favor of structured JSON.
}

// Styles builds terminal styles from a theme, filling any missing colors.
func Styles(theme config.Theme) Palette {
	defaults := config.DefaultTheme()
	if theme.Primary == "" {
		theme.Primary = defaults.Primary
	}
	if theme.Success == "" {
		theme.Success = defaults.Success
	}
	if theme.Warning == "" {
		theme.Warning = defaults.Warning
	}
	if theme.Error == "" {
		theme.Error = defaults.Error
	}
	if theme.TableHeader == "" {
		theme.TableHeader = theme.Primary
	}
	if theme.TableID == "" {
		theme.TableID = defaults.TableID
	}
	if theme.TableFormat == "" {
		theme.TableFormat = theme.Success
	}
	if theme.TableMetric == "" {
		theme.TableMetric = theme.Warning
	}
	if theme.TableRepeating == "" {
		theme.TableRepeating = defaults.TableRepeating
	}
	if theme.KeyText == "" {
		theme.KeyText = defaults.KeyText
	}
	if theme.ValueText == "" {
		theme.ValueText = defaults.ValueText
	}
	if theme.Spinner == "" {
		theme.Spinner = theme.Primary
	}
	style := func(color string) lipgloss.Style { return lipgloss.NewStyle().Foreground(lipgloss.Color(color)) }
	return Palette{
		Label: style(theme.Primary).Bold(true), OK: style(theme.Success).Bold(true), Warn: style(theme.Warning).Bold(true), Bad: style(theme.Error).Bold(true),
		TableHeader: style(theme.TableHeader).Bold(true).Underline(true),
		TableID:     style(theme.TableID), TableFormat: style(theme.TableFormat), TableMetric: style(theme.TableMetric), TableRepeating: style(theme.TableRepeating),
		KeyText: style(theme.KeyText).Bold(true), ValueText: style(theme.ValueText), Spinner: style(theme.Spinner),
	}
}

// ThemeConfig displays configured semantic colors with colored value samples.
func ThemeConfig(theme config.Theme, palette Palette) {
	colors := []struct{ name, value string }{
		{"primary", theme.Primary}, {"success", theme.Success}, {"warning", theme.Warning}, {"error", theme.Error},
		{"table_header", theme.TableHeader}, {"table_id", theme.TableID}, {"table_format", theme.TableFormat},
		{"table_metric", theme.TableMetric}, {"table_repeating", theme.TableRepeating}, {"key_text", theme.KeyText},
		{"value_text", theme.ValueText}, {"spinner", theme.Spinner},
	}
	fmt.Println(palette.Label.Render("Theme colors"))
	for _, color := range colors {
		sample := lipgloss.NewStyle().Foreground(lipgloss.Color(color.value)).Render(color.value)
		fmt.Printf("  %s  %s\n", palette.KeyText.Render(color.name), sample)
	}
}

// Error formats an application error for terminal display.
func Error(err error) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Render("✗ " + err.Error())
}

// JSON prints an indented AniList response using the selected palette.
func JSON(raw []byte, p Palette) error {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	if p.JSON {
		return JSONValue(value)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(p.Label.Render("AniList response"))
	fmt.Println(p.ValueText.Render(string(data)))
	return nil
}

// JSONValue writes a value as indented JSON to standard output.
func JSONValue(value any) error {
	return JSONWriter(os.Stdout, value)
}

// JSONWriter writes an indented JSON value to the supplied writer.
func JSONWriter(writer io.Writer, value any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

// ListJSON prints cached entries as indented JSON without terminal styling.
func ListJSON(entries []state.Entry) error {
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

// List displays cached anime or manga entries with responsive column widths.
func List(entries []state.Entry, p Palette) {
	if len(entries) == 0 {
		fmt.Println(p.Warn.Render("No entries match these filters"))
		return
	}
	now := time.Now()
	isManga := len(entries) > 0 && strings.EqualFold(entries[0].Type, "MANGA")
	secondaryHeader := "NEXT EP IN"
	if isManga {
		secondaryHeader = "FORMAT"
	}
	terminalWidth := outputWidth()
	if terminalWidth > 0 && terminalWidth < 20 {
		renderNarrowList(entries, p, now, terminalWidth, isManga)
		return
	}
	showNext := terminalWidth == 0 || terminalWidth >= 40
	progressLabel := "PROGRESS"
	if !showNext {
		progressLabel = "PROG"
	}
	idWidth, progressWidth := len("ID"), len(progressLabel)
	nextWidth, maxTitleWidth := lipgloss.Width(secondaryHeader), 0
	for _, entry := range entries {
		idWidth = max(idWidth, lipgloss.Width(fmt.Sprint(entry.ID)))
		progressWidth = max(progressWidth, lipgloss.Width(progressText(entry)))
		secondary := countdown(entry.AiringAt, now)
		if isManga {
			secondary = formatLabel(entry.Format)
		}
		nextWidth = max(nextWidth, lipgloss.Width(secondary))
		maxTitleWidth = max(maxTitleWidth, lipgloss.Width(cleanTitle(entry.Title)))
	}

	titleLabel := "TITLE"
	if terminalWidth > 0 && terminalWidth < 24 {
		titleLabel = "T"
	}
	titleWidth := maxTitleWidth
	if terminalWidth > 0 {
		if showNext {
			titleWidth = terminalWidth - 8 - idWidth - nextWidth - progressWidth
		} else {
			titleWidth = terminalWidth - 6 - idWidth - progressWidth
		}
		titleWidth = max(lipgloss.Width(titleLabel), titleWidth)
	}

	header := p.TableHeader
	if showNext {
		fmt.Printf("  %s  %s  %s  %s\n",
			padLeft(header.Render("ID"), idWidth),
			padRight(header.Render(secondaryHeader), nextWidth),
			padLeft(header.Render(progressLabel), progressWidth),
			header.Render(titleLabel))
	} else {
		fmt.Printf("  %s  %s  %s\n",
			padLeft(header.Render("ID"), idWidth),
			padLeft(header.Render(progressLabel), progressWidth),
			header.Render(titleLabel))
	}
	fmt.Println()
	for _, entry := range entries {
		title := cleanTitle(entry.Title)
		if title == "" {
			title = fmt.Sprintf("media #%d", entry.ID)
		}
		if entry.Status == "REPEATING" {
			title = p.TableRepeating.Render("(R) ") + title
		}
		if terminalWidth > 0 {
			title = ansi.Truncate(title, titleWidth, "…")
		}
		id := p.TableID.Render(padLeft(fmt.Sprint(entry.ID), idWidth))
		progress := p.TableMetric.Render(padLeft(progressText(entry), progressWidth))
		if showNext {
			secondary := countdown(entry.AiringAt, now)
			secondaryStyle := p.TableFormat
			if isManga {
				secondary = formatLabel(entry.Format)
			}
			if secondary == "—" || secondary == "" {
				secondaryStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#69737D"))
			}
			secondary = ansi.Truncate(secondary, nextWidth, "…")
			fmt.Printf("  %s  %s  %s  %s\n", id, secondaryStyle.Render(padRight(secondary, nextWidth)), progress, title)
		} else {
			fmt.Printf("  %s  %s  %s\n", id, progress, title)
		}
	}
}

// renderNarrowList uses a stacked layout when the terminal cannot fit columns.
func renderNarrowList(entries []state.Entry, p Palette, now time.Time, width int, isManga bool) {
	idWidth, progressWidth := len("ID"), len("PROG")
	for _, entry := range entries {
		idWidth = max(idWidth, lipgloss.Width(fmt.Sprint(entry.ID)))
		progressWidth = max(progressWidth, lipgloss.Width(progressText(entry)))
	}
	progressWidth = min(progressWidth, max(1, width-idWidth-4))
	header := p.TableHeader
	fmt.Printf("  %s  %s\n", padLeft(header.Render("ID"), idWidth), padLeft(header.Render("PROG"), progressWidth))
	fmt.Println()
	titleWidth := max(1, width-2)
	for _, entry := range entries {
		id := p.TableID.Render(padLeft(fmt.Sprint(entry.ID), idWidth))
		progress := p.TableMetric.Render(padLeft(progressText(entry), progressWidth))
		fmt.Printf("  %s  %s\n", id, progress)
		title := cleanTitle(entry.Title)
		if title == "" {
			title = fmt.Sprintf("media #%d", entry.ID)
		}
		if entry.Status == "REPEATING" {
			title = p.TableRepeating.Render("(R) ") + title
		}
		fmt.Printf("  %s\n", ansi.Truncate(title, titleWidth, "…"))
		if isManga && entry.Format != "" {
			fmt.Printf("  %s %s\n", p.TableFormat.Render("Format"), formatLabel(entry.Format))
		} else if entry.AiringAt > now.Unix() {
			fmt.Printf("  %s %s\n", p.TableFormat.Render("Next"), countdown(entry.AiringAt, now))
		}
	}
}

// MediaSearch decodes and renders AniList search results as an aligned list.
func MediaSearch(raw []byte, p Palette) error {
	var result struct {
		Page struct {
			Media []struct {
				ID           int    `json:"id"`
				Format       string `json:"format"`
				AverageScore *int   `json:"averageScore"`
				Title        struct {
					Romaji  string `json:"romaji"`
					English string `json:"english"`
					Native  string `json:"native"`
				} `json:"title"`
			} `json:"media"`
		} `json:"Page"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return err
	}
	if len(result.Page.Media) == 0 {
		fmt.Println(p.Warn.Render("No search results"))
		return nil
	}
	rows := make([][]string, 0, len(result.Page.Media))
	for _, media := range result.Page.Media {
		title := media.Title.English
		if title == "" {
			title = media.Title.Romaji
		}
		if title == "" {
			title = media.Title.Native
		}
		title = emptyValue(cleanTitle(title))
		score := "?"
		if media.AverageScore != nil {
			score = fmt.Sprintf("%d%%", *media.AverageScore)
		}
		rows = append(rows, []string{fmt.Sprint(media.ID), formatLabel(media.Format), score, cleanTitle(title)})
	}
	return renderTable([]string{"ID", "FORMAT", "SCORE", "TITLE"}, rows, []lipgloss.Style{p.TableID, p.TableFormat, p.TableMetric, p.ValueText}, 3, p)
}

// keyValue is one labeled value in a media detail view.
type keyValue struct {
	Key, Value string
	Spacer     bool
}

// MediaDetails decodes an AniList media response and prints its detail fields.
func MediaDetails(raw []byte, p Palette) error {
	var response struct {
		Media struct {
			ID    int  `json:"id"`
			MALID *int `json:"idMal"`
			Title struct {
				English string `json:"english"`
				Romaji  string `json:"romaji"`
				Native  string `json:"native"`
			} `json:"title"`
			Description  string   `json:"description"`
			Type         string   `json:"type"`
			Format       string   `json:"format"`
			Status       string   `json:"status"`
			Episodes     *int     `json:"episodes"`
			Chapters     *int     `json:"chapters"`
			Volumes      *int     `json:"volumes"`
			AverageScore *int     `json:"averageScore"`
			MeanScore    *int     `json:"meanScore"`
			Popularity   *int     `json:"popularity"`
			Favourites   *int     `json:"favourites"`
			Genres       []string `json:"genres"`
			Synonyms     []string `json:"synonyms"`
			Tags         []struct {
				Name string `json:"name"`
				Rank int    `json:"rank"`
			} `json:"tags"`
			Studios struct {
				Nodes []struct {
					Name string `json:"name"`
				} `json:"nodes"`
			} `json:"studios"`
			SiteURL string `json:"siteUrl"`
		} `json:"Media"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return err
	}
	media := response.Media
	value := func(n *int) string {
		if n == nil {
			return "—"
		}
		return fmt.Sprint(*n)
	}
	malID := "—"
	if media.MALID != nil {
		malID = fmt.Sprint(*media.MALID)
	}
	chapterEpisode, label := value(media.Episodes), "Episodes"
	if strings.EqualFold(media.Type, "MANGA") {
		chapterEpisode, label = value(media.Chapters), "Chapters"
	}
	genres := strings.Join(media.Genres, ", ")
	synonyms := strings.Join(media.Synonyms, ", ")
	tags := make([]string, 0, len(media.Tags))
	for _, tag := range media.Tags {
		tags = append(tags, fmt.Sprintf("%s (%d)", tag.Name, tag.Rank))
	}
	studios := make([]string, 0, len(media.Studios.Nodes))
	for _, studio := range media.Studios.Nodes {
		studios = append(studios, studio.Name)
	}
	items := []keyValue{
		{Key: "ID", Value: fmt.Sprint(media.ID)}, {Key: "MAL ID", Value: malID},
		{Key: "English Title", Value: emptyValue(media.Title.English)}, {Key: "Romaji Title", Value: emptyValue(media.Title.Romaji)}, {Key: "Native Title", Value: emptyValue(media.Title.Native), Spacer: true},
		{Key: "Format", Value: emptyValue(formatLabel(media.Format))}, {Key: "Status", Value: emptyValue(media.Status)}, {Key: label, Value: chapterEpisode}, {Key: "Volumes", Value: value(media.Volumes)},
		{Key: "Average Score", Value: percentValue(media.AverageScore)}, {Key: "Mean Score", Value: percentValue(media.MeanScore)}, {Key: "Popularity", Value: value(media.Popularity)}, {Key: "Favourites", Value: value(media.Favourites), Spacer: true},
		{Key: "Genres", Value: emptyValue(genres)}, {Key: "Tags", Value: emptyValue(strings.Join(tags, ", "))}, {Key: "Studios", Value: emptyValue(strings.Join(studios, ", "))}, {Key: "Synonyms", Value: emptyValue(synonyms), Spacer: true},
		{Key: "Description", Value: emptyValue(media.Description)}, {Key: "Site URL", Value: emptyValue(media.SiteURL)},
	}
	return KeyValues(items, p)
}

// KeyValues prints aligned labels and wraps long values to terminal width.
func KeyValues(items []keyValue, p Palette) error {
	keyWidth, terminalWidth := 0, outputWidth()
	for _, item := range items {
		keyWidth = max(keyWidth, lipgloss.Width(item.Key))
	}
	if terminalWidth == 0 {
		terminalWidth = 100
	}
	valueWidth := max(1, terminalWidth-keyWidth-6)
	for _, item := range items {
		key := p.KeyText.Width(keyWidth).Align(lipgloss.Right).Render(item.Key)
		wrapped := ansi.Wordwrap(cleanTitle(item.Value), valueWidth, " ")
		lines := strings.Split(wrapped, "\n")
		fmt.Printf("%s : %s\n", key, p.ValueText.Render(lines[0]))
		for _, line := range lines[1:] {
			fmt.Printf("%s   %s\n", strings.Repeat(" ", keyWidth), p.ValueText.Render(line))
		}
		if item.Spacer {
			fmt.Println()
		}
	}
	return nil
}

// emptyValue substitutes an em dash for an empty or whitespace-only value.
func emptyValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return "—"
	}
	return value
}

// percentValue formats an optional integer score as a percentage.
func percentValue(value *int) string {
	if value == nil {
		return "—"
	}
	return fmt.Sprintf("%d%%", *value)
}

// renderTable aligns styled cells and gives the flexible column remaining width.
func renderTable(headers []string, rows [][]string, styles []lipgloss.Style, flex int, p Palette) error {
	widths := make([]int, len(headers))
	maxWidths := make([]int, len(headers))
	for i, header := range headers {
		widths[i] = lipgloss.Width(header)
		maxWidths[i] = widths[i]
	}
	for _, row := range rows {
		for i, cell := range row {
			maxWidths[i] = max(maxWidths[i], lipgloss.Width(cell))
		}
	}
	terminalWidth := outputWidth()
	for i := range widths {
		if i != flex {
			widths[i] = maxWidths[i]
		}
	}
	if terminalWidth > 0 {
		fixed := 0
		for i, width := range widths {
			if i != flex {
				fixed += width + 2
			}
		}
		widths[flex] = max(lipgloss.Width(headers[flex]), terminalWidth-fixed)
	} else {
		widths[flex] = maxWidths[flex]
	}
	for i, header := range headers {
		if i > 0 {
			fmt.Print("  ")
		}
		cell := p.TableHeader.Render(header)
		if i < flex {
			cell = padLeft(cell, widths[i])
		}
		fmt.Print(cell)
	}
	fmt.Println()
	fmt.Println()
	for _, row := range rows {
		for i, cell := range row {
			if terminalWidth > 0 {
				cell = ansi.Truncate(cell, widths[i], "…")
			}
			style := styles[i]
			if i == flex {
				style = p.ValueText
			}
			if i < flex {
				cell = padLeft(cell, widths[i])
			}
			if i > 0 {
				fmt.Print("  ")
			}
			fmt.Print(style.Render(cell))
		}
		fmt.Println()
	}
	return nil
}

// formatLabel turns AniList format enums into readable labels.
func formatLabel(format string) string {
	labels := map[string]string{"TV": "Tv", "TV_SHORT": "Tv Short", "MOVIE": "Movie", "SPECIAL": "Special", "OVA": "Ova", "ONA": "Ona", "MUSIC": "Music", "MANGA": "Manga", "NOVEL": "Novel", "ONE_SHOT": "One Shot"}
	if label, ok := labels[format]; ok {
		return label
	}
	if format == "" {
		return "—"
	}
	return strings.Title(strings.ToLower(strings.ReplaceAll(format, "_", " ")))
}

// progressText formats progress and total, omitting an unknown total.
func progressText(entry state.Entry) string {
	if entry.Total > 0 {
		return fmt.Sprintf("%d/%d", entry.Progress, entry.Total)
	}
	return fmt.Sprint(entry.Progress)
}

// countdown formats the time until an episode airs, or a dash if unavailable.
func countdown(airingAt int64, now time.Time) string {
	if airingAt <= now.Unix() {
		return "—"
	}
	remaining := time.Unix(airingAt, 0).Sub(now)
	days := int(remaining.Hours()) / 24
	hours := int(remaining.Hours()) % 24
	minutes := int(remaining.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %02dh %02dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %02dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", max(1, minutes))
}

// cleanTitle replaces control characters so titles cannot break terminal layout.
func cleanTitle(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
}

// padLeft aligns a possibly ANSI-styled value to the right of its column.
func padLeft(value string, width int) string {
	return strings.Repeat(" ", max(0, width-lipgloss.Width(value))) + value
}

// padRight aligns a possibly ANSI-styled value to the left of its column.
func padRight(value string, width int) string {
	return value + strings.Repeat(" ", max(0, width-lipgloss.Width(value)))
}

// outputWidth returns the terminal width, falling back to the COLUMNS variable.
func outputWidth() int {
	if width, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && width > 0 {
		return width
	}
	if width, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && width > 0 {
		return width
	}
	return 0
}

// StartSpinner writes to stderr only when it is attached to a terminal, keeping
// redirected command output machine-readable.
// StartSpinner displays progress and returns a function that stops and clears it.
func StartSpinner(message string, spinnerStyle ...lipgloss.Style) func() {
	file := os.Stderr
	info, err := file.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return func() {}
	}
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(config.DefaultTheme().Spinner))
	if len(spinnerStyle) > 0 {
		style = spinnerStyle[0]
	}
	done, finished := make(chan struct{}), make(chan struct{})
	var once sync.Once
	go func() {
		defer close(finished)
		ticker := time.NewTicker(90 * time.Millisecond)
		defer ticker.Stop()
		index := 0
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				frame := style.Render(frames[index%len(frames)])
				_, _ = fmt.Fprintf(file, "\r\x1b[K%s %s", frame, message)
				index++
			}
		}
	}()
	return func() {
		once.Do(func() { close(done); <-finished; _, _ = fmt.Fprint(file, "\r\x1b[K") })
	}
}
