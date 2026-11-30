package render

import (
	"myt/internal/config"
	"myt/internal/constant"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

var highlightColor = lipgloss.Color("62")
var inactiveColor = lipgloss.Color("240")
var dangerColor = lipgloss.Color("9")
var safeColor = lipgloss.Color("10")

// Help renders the help overlay. keys maps each constant.ActionXxx name to
// its currently configured display string (see KeyMap.DisplayAll), so
// rebinding a key in the config file is reflected here too.
func Help(keys map[string]string) string {
	type row struct {
		label string
		desc  string
	}

	renderSection := func(title string, rows []row) []string {
		maxLabel := 0
		for _, r := range rows {
			if w := lipgloss.Width(r.label); w > maxLabel {
				maxLabel = w
			}
		}
		lines := []string{lipgloss.NewStyle().Foreground(highlightColor).Bold(true).Render(title)}
		for _, r := range rows {
			pad := strings.Repeat(" ", maxLabel-lipgloss.Width(r.label)+2)
			lines = append(lines, "  "+r.label+pad+r.desc)
		}
		return lines
	}

	var lines []string
	lines = append(lines, renderSection("== Global Shortcuts ==", []row{
		{"[" + keys[constant.ActionFocusNext] + "]", "Focus Next Panel"},
		{"[" + keys[constant.ActionFocusPrev] + "]", "Focus Previous Panel"},
		{"[" + keys[constant.ActionBack] + "]", "Back To Previous Screen"},
		{"[" + keys[constant.ActionClearScreen] + "]", "Clear Result"},
		{"[" + keys[constant.ActionReload] + "]", "Reload Schema Panel"},
		{"[" + keys[constant.ActionHelp] + "]", "Help"},
		{"[" + keys[constant.ActionQuit] + "]", "Exit"},
	})...)
	lines = append(lines, "")
	lines = append(lines, renderSection("== Schema Panels ==", []row{
		{"[" + keys[constant.ActionCursorUp] + " / " + keys[constant.ActionCursorDown] + "]", "Move Cursor"},
		{"[" + keys[constant.ActionConfirm] + "]", "Select item / Insert to SQL"},
	})...)
	lines = append(lines, "")
	lines = append(lines, renderSection("== SQL Panel ==", []row{
		{"[" + keys[constant.ActionAutocomplete] + "]", "Auto Complete"},
		{"[" + keys[constant.ActionFormatCycle] + "]", "Change Output Format"},
		{"[" + keys[constant.ActionRunQuery] + "]", "Run SQL"},
		{"[" + keys[constant.ActionClearEditor] + "]", "Clear SQL"},
	})...)

	helpContent := lipgloss.JoinVertical(lipgloss.Left, lines...)

	helpBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder(), true).
		BorderForeground(highlightColor).
		Width(78).
		Height(16).
		Padding(0, 3).
		Render(helpContent)

	return helpBox
}

func Config(configs []config.Config, configCursor int, errorMsg string, keys map[string]string) string {
	var s MyStringBuilder
	s.WriteStrings("\n", lipgloss.NewStyle().Foreground(highlightColor).Bold(true).Render(" Select Connection"), "\n\n")

	if errorMsg != "" {
		s.WriteStrings(lipgloss.NewStyle().Foreground(dangerColor).Render("Error: "+errorMsg), "\n\n")
	}

	maxEndpoint := 8

	type rowData struct {
		name     string
		endpoint string
		mode     string
		network  string
	}

	var rows []rowData
	for _, cfg := range configs {
		endpoint := cfg.Host + ":" + strconv.Itoa(cfg.Port)

		mode := "[Read Only]"
		if cfg.ReadWrite {
			mode = "[Read-Write]"
		}

		network := ""
		if cfg.SSHHost != "" {
			network = "[SSH]"
		}

		if lipgloss.Width(endpoint) > maxEndpoint {
			maxEndpoint = lipgloss.Width(endpoint)
		}

		rows = append(rows, rowData{truncateText(cfg.Name, 28), endpoint, mode, network})
	}

	nameStyle := lipgloss.NewStyle().Width(30)
	endpointStyle := lipgloss.NewStyle().Width(maxEndpoint + 2)
	modeStyle := lipgloss.NewStyle().Width(14)

	headerStyle := lipgloss.NewStyle().Foreground(inactiveColor).Bold(true)
	s.WriteStrings(
		"   ",
		nameStyle.Render(headerStyle.Render("NAME")),
		endpointStyle.Render(headerStyle.Render("ENDPOINT")),
		modeStyle.Render(headerStyle.Render("MODE")),
		headerStyle.Render("NETWORK"),
		"\n",
	)

	total := 33 + (maxEndpoint + 2) + 14 + 7
	s.WriteStrings(" "+lipgloss.NewStyle().Foreground(inactiveColor).Render(strings.Repeat("─", total)), "\n")

	for i, r := range rows {
		cursor := "  "
		var rowStyle lipgloss.Style

		if configCursor == i {
			cursor = lipgloss.NewStyle().Foreground(highlightColor).Render("> ")
			rowStyle = lipgloss.NewStyle().Foreground(highlightColor).Bold(true)
		} else {
			rowStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
		}

		var renderedMode string
		if configCursor == i {
			renderedMode = rowStyle.Render(r.mode)
		} else {
			modeColor := safeColor
			if r.mode == "[Read-Write]" {
				modeColor = dangerColor
			}
			renderedMode = lipgloss.NewStyle().Foreground(modeColor).Render(r.mode)
		}

		ssh := ""
		if r.network != "" {
			if configCursor == i {
				ssh = rowStyle.Render(r.network)
			} else {
				ssh = lipgloss.NewStyle().Foreground(lipgloss.Color("36")).Render(r.network)
			}
		}

		s.WriteStrings(
			cursor,
			nameStyle.Render(rowStyle.Render(r.name)),
			endpointStyle.Render(rowStyle.Render(r.endpoint)),
			modeStyle.Render(renderedMode),
			ssh,
			"\n",
		)
	}

	s.WriteStrings("\n   [", keys[constant.ActionConfirm], "] Connect | [", keys[constant.ActionQuit], "] Quit\n")
	return s.String()
}

func DbSelect(dbNames []string, dbCursor int, errorMsg string, keys map[string]string) string {
	var s MyStringBuilder
	s.WriteStrings("\n", lipgloss.NewStyle().Foreground(highlightColor).Bold(true).Render(" Select Database"), "\n\n")

	if errorMsg != "" {
		s.WriteStrings(lipgloss.NewStyle().Foreground(dangerColor).Render("Error: "+errorMsg), "\n\n")
	}

	for i, name := range dbNames {
		cursor := "  "
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

		if dbCursor == i {
			cursor = lipgloss.NewStyle().Foreground(highlightColor).Render("> ")
			style = lipgloss.NewStyle().Foreground(highlightColor).Bold(true)
		}

		s.WriteStrings(cursor, style.Render(name), "\n")
	}

	s.WriteStrings("\n   [", keys[constant.ActionConfirm], "] Select | [", keys[constant.ActionBack], "] Cancel | [", keys[constant.ActionQuit], "] Quit\n")
	return s.String()
}

func PasswordPrompt(target string, inputView string, errorMsg string, conName string, keys map[string]string) string {

	var s MyStringBuilder

	if errorMsg != "" {
		s.WriteStrings(lipgloss.NewStyle().Foreground(dangerColor).Render("Error: "+errorMsg), "\n\n")
	}

	label := "🔐 MySQL Password Required"
	if target == "SSH" {
		label = "🔑 SSH Password Required"
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Bold(true).Render(conName),
		"",
		lipgloss.NewStyle().Foreground(lipgloss.Color("62")).Bold(true).Render(label),
		"",
		inputView,
		"",
		lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(" ["+keys[constant.ActionConfirm]+"] Submit | ["+keys[constant.ActionBack]+"] Cancel | ["+keys[constant.ActionQuit]+"] Quit"),
	)

	s.WriteString(content)

	return lipgloss.NewStyle().
		Render(lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).Padding(1, 3).Width(78).Render(s.String()))

}

func HeaderBar(connName string, dbName string, rw bool, width int) string {

	info := lipgloss.NewStyle().Background(lipgloss.Color(highlightColor)).Render(connName + ": " + dbName)

	if lipgloss.Width(info) < width {
		pd := lipgloss.NewStyle().Background(lipgloss.Color(highlightColor)).Render(strings.Repeat(" ", (width-lipgloss.Width(info))/2))
		info = pd + info + pd
		if lipgloss.Width(info) < width {
			info += lipgloss.NewStyle().Background(lipgloss.Color(highlightColor)).Render(strings.Repeat(" ", width-lipgloss.Width(info)))
		}
	}
	header := truncateText(info, width)

	return lipgloss.NewStyle().
		Bold(true).
		Render(header)
}

func SchemaPanels(focusPanel constant.Focus, databases []string, tables []string, columns []string, dbCursor int, tblCursor int, colCursor int, width int) string {

	paneWidth := (width - 4) / 2
	if paneWidth < 10 {
		paneWidth = 10
	}

	adjust := 0
	if width%2 != 0 {
		adjust = 1
	}

	middlePane := schemaPanel(tblCursor, tables, "Tables", paneWidth, focusPanel == constant.FocusTable)
	rightPane := schemaPanel(colCursor, columns, "Columns", paneWidth+adjust, focusPanel == constant.FocusColumn)

	return lipgloss.JoinHorizontal(lipgloss.Top, middlePane, rightPane)
}

func schemaPanel(cursor int, items []string, title string, width int, isFocused bool) string {
	var str MyStringBuilder

	borderColor := inactiveColor
	if isFocused {
		borderColor = highlightColor
	}
	borderStyle := lipgloss.NewStyle().Foreground(borderColor)

	str.WriteStrings(borderStyle.Render("┌─ "+title+" ─"+strings.Repeat("─", width-4-len(title))+"┐"), "\n")

	st := cursor - 2
	if st < 0 {
		st = 0
	}
	for i := 0; i < 5; i++ {
		idx := st + i
		line := ""
		isSelected := false

		if idx < len(items) {
			isSelected = (cursor == idx)
			line = truncateTextWithPrfx(items[idx], isSelected, width)
		} else {
			line = truncateTextWithPrfx("", false, width)
		}

		if isSelected && isFocused {
			line = lipgloss.NewStyle().Foreground(highlightColor).Render(line)
		}

		str.WriteStrings(borderStyle.Render("│")+line+borderStyle.Render("│"), "\n")
	}
	str.WriteString(borderStyle.Render("└" + strings.Repeat("─", width) + "┘"))

	return str.String()
}

func truncateTextWithPrfx(name string, isSelected bool, with int) string {
	prefix := "  "
	if isSelected {
		prefix = "> "
	}
	return truncateText(prefix+name, with)
}

func truncateText(name string, maxWidth int) string {
	currentWidth := lipgloss.Width(name)
	if currentWidth <= maxWidth {
		return name + strings.Repeat(" ", maxWidth-currentWidth)
	}

	var w int
	var sb strings.Builder
	for _, r := range name {
		rw := runewidth.RuneWidth(r)
		if w+rw > maxWidth-2 {
			break
		}
		sb.WriteRune(r)
		w += rw
	}

	result := sb.String() + ".."
	finalWidth := w + 2
	if finalWidth < maxWidth {
		result += strings.Repeat(" ", maxWidth-finalWidth)
	}

	return result
}

func QueryPanel(isFocused bool, format OutputFormat, text string, rw bool, txPending bool, connName string, width int) string {
	sqlBorderColor := inactiveColor
	if isFocused {
		sqlBorderColor = highlightColor
	}

	mode := lipgloss.NewStyle().Foreground(safeColor).Render("[Read Only]")
	if rw {
		mode = lipgloss.NewStyle().Foreground(dangerColor).Render("[Read-Write]")
	}

	var formats []string
	for i, name := range FormatNames {
		style := lipgloss.NewStyle().Padding(0, 1)
		if int(format) == i {
			style = style.Background(highlightColor).Foreground(lipgloss.Color("230")).Bold(true)
		} else {
			style = style.Foreground(inactiveColor)
		}
		formats = append(formats, style.Render(name))
	}
	formatBar := lipgloss.JoinHorizontal(lipgloss.Top, formats...)

	metaInfo := lipgloss.JoinHorizontal(lipgloss.Top,
		mode,
		lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(" Format: "),
		formatBar,
	)

	var statusBar string
	if rw && txPending {
		txAlert := lipgloss.NewStyle().
			Foreground(lipgloss.Color("208")).
			Bold(true).
			Render("⚠️ Uncommitted changes! Please run COMMIT or ROLLBACK.")

		statusBar = lipgloss.JoinVertical(lipgloss.Left, metaInfo, txAlert)
	} else {
		statusBar = lipgloss.JoinVertical(lipgloss.Left, metaInfo)
	}

	innerWidth := width - 2
	title := "SQL Editor"
	if innerWidth < len(title)+4 {
		innerWidth = len(title) + 4
	}

	var sb MyStringBuilder
	borderStyle := lipgloss.NewStyle().Foreground(sqlBorderColor)
	sb.WriteStrings(borderStyle.Render("┌─ "+title+" ─"+strings.Repeat("─", innerWidth-4-len(title))+"┐"), "\n")

	sqlContent := lipgloss.JoinVertical(lipgloss.Left, text, "", statusBar)
	lines := strings.Split(sqlContent, "\n")

	for _, line := range lines {
		w := lipgloss.Width(line)
		if w < innerWidth {
			line += strings.Repeat(" ", innerWidth-w)
		}
		sb.WriteStrings(borderStyle.Render("│")+line+borderStyle.Render("│"), "\n")
	}

	sb.WriteString(borderStyle.Render("└" + strings.Repeat("─", innerWidth) + "┘"))

	return sb.String()
}

func ConfirmPrompt(title string, msg string, yesmsg string, nomsg string, keys map[string]string) string {
	content := lipgloss.JoinVertical(lipgloss.Center,
		lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Bold(true).Render("⚠️ "+title),
		"",
		msg,
		"",
		lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("["+keys[constant.ActionConfirmYes]+"] "+yesmsg+"  /  ["+keys[constant.ActionConfirmNo]+"] "+nomsg),
	)

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("208")).
		Padding(1, 4).
		Margin(2, 0).
		Render(content)
}
