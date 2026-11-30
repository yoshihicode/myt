package core

import (
	"context"
	"myt/internal/constant"
	"myt/internal/database"
	"myt/internal/render"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.SqlInput.SetWidth(m.ContentWidth() - 2)
		var cmds []tea.Cmd
		cmds = append(cmds, tea.Println("\033[3J"))
		cmds = append(cmds, tea.ClearScreen)
		return m, tea.Sequence(cmds...)
	case tea.KeyMsg:

		if m.KeyMap.Is(msg, ActionQuit) {
			m.Close()
			return m, tea.Quit
		}

		if m.State == constant.AppStateConfig {
			switch m.KeyMap.Action(msg) {
			case ActionCursorUp:
				if m.ConfigCursor > 0 {
					m.ConfigCursor--
				}
			case ActionCursorDown:
				if m.ConfigCursor < len(m.Configs)-1 {
					m.ConfigCursor++
				}
			case ActionConfirm:
				if m.Configs[m.ConfigCursor].SSHUser != "" && m.Configs[m.ConfigCursor].SSHKey == "" && m.Configs[m.ConfigCursor].SSHPass == "" {
					m.SetPasswordSubmit("SSH")
					return m, textinput.Blink
				}

				if m.Configs[m.ConfigCursor].Pass == "" {
					m.SetPasswordSubmit("DB")
					return m, textinput.Blink
				}

				netType, err := m.GetNetType()
				if err != nil {
					m.ErrorMsg = err.Error()
					return m, nil
				}
				err = m.InitConnection(m.Configs[m.ConfigCursor], netType)
				if err != nil {
					m.ErrorMsg = err.Error()
				} else {
					m.State = constant.AppStateDBSelect
				}
			default:
				if r, ok := jumpRune(msg); ok {
					names := make([]string, len(m.Configs))
					for i, c := range m.Configs {
						names[i] = c.Name
					}
					m.ConfigCursor = jumpToPrefix(names, m.ConfigCursor, r)
				}
			}
			return m, nil
		}

		if m.State == constant.AppStatePassword {
			m.PasswordInput, cmd = m.PasswordInput.Update(msg)

			switch m.KeyMap.Action(msg) {
			case ActionConfirm:
				m.ErrorMsg = ""
				v := m.PasswordInput.Value()

				switch m.PromptTarget {
				case "SSH":
					m.Configs[m.ConfigCursor].SSHPass = v
					if m.Configs[m.ConfigCursor].Pass == "" {
						m.SetPasswordSubmit("DB")
						return m, textinput.Blink
					}
					netType, err := m.GetNetType()
					if err != nil {
						m.ErrorMsg = err.Error()
						m.Configs[m.ConfigCursor].SSHPass = ""
						m.SetPasswordSubmit("SSH")
						return m, textinput.Blink
					}
					err = m.InitConnection(m.Configs[m.ConfigCursor], netType)
					if err != nil {
						m.ErrorMsg = err.Error()
						m.Configs[m.ConfigCursor].Pass = ""
						m.SetPasswordSubmit("DB")
						return m, textinput.Blink
					} else {
						m.ErrorMsg = ""
						m.State = constant.AppStateDBSelect
					}
					return m, nil

				case "DB":
					m.Configs[m.ConfigCursor].Pass = v
					netType, err := m.GetNetType()
					if err != nil {
						m.ErrorMsg = err.Error()
						m.Configs[m.ConfigCursor].SSHPass = ""
						m.Configs[m.ConfigCursor].Pass = ""
						m.SetPasswordSubmit("SSH")
						return m, textinput.Blink
					}
					err = m.InitConnection(m.Configs[m.ConfigCursor], netType)
					if err != nil {
						m.ErrorMsg = err.Error()
						m.Configs[m.ConfigCursor].Pass = ""
						m.SetPasswordSubmit("DB")
						return m, textinput.Blink
					} else {
						m.State = constant.AppStateDBSelect
					}
					return m, nil
				}

			case ActionBack:
				if m.ConnectionSelect {
					m.State = constant.AppStateConfig
					m.ErrorMsg = ""
					return m, nil
				} else {
					m.Close()
					return m, tea.Quit
				}
			}
			return m, cmd
		}

		if m.State == constant.AppStateDBSelect {
			switch m.KeyMap.Action(msg) {
			case ActionCursorUp:
				if m.DBCursor > 0 {
					m.DBCursor--
				}
			case ActionCursorDown:
				if m.DBCursor < len(m.Databases)-1 {
					m.DBCursor++
				}
			case ActionBack:
				if m.ConnectionSelect {
					m.State = constant.AppStateConfig
					m.DBCursor = 0
					m.TableCursor = 0
					m.ColumnCursor = 0
					m.FocusPanel = 0
					m.ErrorMsg = ""
					return m, nil
				} else {
					m.Close()
					return m, tea.Quit
				}
			case ActionConfirm:
				m.Connect(m.Configs[m.ConfigCursor])
				m.State = constant.AppStateMain
				if len(m.Tables) > 0 {
					m.FocusPanel = constant.FocusTable
				}
				return m, nil
			default:
				if r, ok := jumpRune(msg); ok {
					m.DBCursor = jumpToPrefix(m.Databases, m.DBCursor, r)
				}
			}
			return m, cmd
		}

		if m.ShowHelp {
			if m.KeyMap.Is(msg, ActionHelp) || m.KeyMap.Is(msg, ActionBack) || m.KeyMap.Is(msg, ActionConfirm) {
				m.ShowHelp = false
			}
			return m, nil
		}

		if m.State == constant.AppStateConfirmPrompt {
			switch {
			case m.KeyMap.Is(msg, ActionConfirmYes):
				return m, m.PromptYesAction()
			case m.KeyMap.Is(msg, ActionConfirmNo), m.KeyMap.Is(msg, ActionBack):
				return m, m.PromptNoAction()
			}
			return m, nil
		}

		if m.KeyMap.Is(msg, ActionClearScreen) {
			var cmds []tea.Cmd
			cmds = append(cmds, tea.Println("\033[3J"))
			cmds = append(cmds, tea.ClearScreen)
			return m, tea.Sequence(cmds...)
		}

		if m.KeyMap.Is(msg, ActionHelp) {
			m.ShowHelp = true
			return m, nil
		}

		if m.KeyMap.Is(msg, ActionFocusNext) {
			m.FocusPanel = (m.FocusPanel + 1) % 3
			if m.FocusPanel == constant.FocusEditor {
				m.SqlInput.Focus()
			} else {
				m.SqlInput.Blur()
			}
			return m, nil
		}

		if m.KeyMap.Is(msg, ActionFocusPrev) {
			m.FocusPanel = (m.FocusPanel - 1 + 3) % 3
			if m.FocusPanel == constant.FocusEditor {
				m.SqlInput.Focus()
			} else {
				m.SqlInput.Blur()
			}
			return m, nil
		}

		if m.KeyMap.Is(msg, ActionFormatCycle) {
			m.OutputFormat = (m.OutputFormat + 1) % render.OutputFormat(len(render.FormatNames))
			return m, nil
		}
		if m.KeyMap.Is(msg, ActionRunQuery) {
			queries := GenQueries(m.SqlInput.Value())
			if m.Configs[m.ConfigCursor].ReadWrite && m.TxPending && HasImplicitCommitDDL(queries) {
				m.State = constant.AppStateConfirmPrompt
				m.PromptMsg = "The query contains DDL statements that will cause an implicit commit.\nAre you sure you want to execute it? (y/n)"
				m.PromptTitle = "Confirm Execute"
				m.PromptYesMsg = "Yes"
				m.PromptNoMsg = "No"
				if m.FocusPanel == constant.FocusEditor {
					m.SqlInput.Blur()
				}
				m.PromptYesAction = func() tea.Cmd {
					if m.FocusPanel == constant.FocusEditor {
						m.SqlInput.Focus()
					}
					m.State = constant.AppStateMain
					return m.ExecuteSQL(queries)
				}
				m.PromptNoAction = func() tea.Cmd {
					if m.FocusPanel == constant.FocusEditor {
						m.SqlInput.Focus()
					}
					m.State = constant.AppStateMain
					return nil
				}

				return m, nil

			}
			return m, m.ExecuteSQL(queries)
		}
		if m.KeyMap.Is(msg, ActionClearEditor) {
			m.SqlInput.SetValue("")
			return m, nil
		}
		if m.KeyMap.Is(msg, ActionReload) {
			m.Connect(m.Configs[m.ConfigCursor])
			return m, nil
		}
		if m.KeyMap.Is(msg, ActionBack) {
			if m.TxPending && m.Configs[m.ConfigCursor].ReadWrite {
				m.State = constant.AppStateConfirmPrompt
				m.PromptMsg = "There are uncommitted changes. Are you sure you want to exit? (y/n)"
				m.PromptTitle = "Confirm Exit"
				m.PromptYesMsg = "Yes"
				m.PromptNoMsg = "No"
				if m.FocusPanel == constant.FocusEditor {
					m.SqlInput.Blur()
				}
				m.PromptYesAction = func() tea.Cmd {
					m.Close()
					m.TableCursor = 0
					m.ColumnCursor = 0
					m.State = constant.AppStateDBSelect
					m.FocusPanel = 0
					m.ErrorMsg = ""
					return nil
				}
				m.PromptNoAction = func() tea.Cmd {
					if m.FocusPanel == constant.FocusEditor {
						m.SqlInput.Focus()
					}
					m.State = constant.AppStateMain
					return nil
				}

				return m, nil

			}

			if m.ConnectionSelect {
				m.Close()
				m.TableCursor = 0
				m.ColumnCursor = 0
				m.State = constant.AppStateDBSelect
				m.FocusPanel = 0
				m.ErrorMsg = ""
				return m, nil
			}
		}

		if m.FocusPanel == constant.FocusEditor {
			if m.KeyMap.Is(msg, ActionAutocomplete) {
				m.Autocomplete()
				return m, nil
			}
			m.TabMatches = nil
			m.SqlInput, cmd = m.SqlInput.Update(msg)
			return m, cmd
		} else {
			switch m.KeyMap.Action(msg) {
			case ActionCursorUp:
				if m.FocusPanel == constant.FocusTable && m.TableCursor > 0 {
					m.TableCursor--
					m.UpdateColumns()
				} else if m.FocusPanel == constant.FocusColumn && m.ColumnCursor > 0 {
					m.ColumnCursor--
				}
			case ActionCursorDown:
				if m.FocusPanel == constant.FocusTable && m.TableCursor < len(m.Tables)-1 {
					m.TableCursor++
					m.UpdateColumns()
				} else if m.FocusPanel == constant.FocusColumn && m.ColumnCursor < len(m.Columns)-1 {
					m.ColumnCursor++
				}
			case ActionConfirm:
				if m.FocusPanel == constant.FocusTable && m.TableCursor < len(m.Tables) {
					m.InsertStringToSQL(m.Tables[m.TableCursor] + " ")
					m.FocusPanel = constant.FocusEditor
					m.SqlInput.Focus()
				} else if m.FocusPanel == constant.FocusColumn && m.ColumnCursor < len(m.Columns) {
					m.InsertStringToSQL(m.Columns[m.ColumnCursor] + " ")
					m.FocusPanel = constant.FocusEditor
					m.SqlInput.Focus()
				}
			default:
				if r, ok := jumpRune(msg); ok {
					if m.FocusPanel == constant.FocusTable {
						m.TableCursor = jumpToPrefix(m.Tables, m.TableCursor, r)
						m.UpdateColumns()
					} else if m.FocusPanel == constant.FocusColumn {
						m.ColumnCursor = jumpToPrefix(m.Columns, m.ColumnCursor, r)
					}
				}
			}
		}

	default:
		if m.FocusPanel == constant.FocusEditor {
			m.SqlInput, cmd = m.SqlInput.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func jumpRune(msg tea.KeyMsg) (rune, bool) {
	if msg.Type != tea.KeyRunes || len(msg.Runes) != 1 {
		return 0, false
	}
	return msg.Runes[0], true
}

func jumpToPrefix(items []string, cursor int, target rune) int {
	n := len(items)
	if n == 0 {
		return cursor
	}
	target = unicode.ToLower(target)
	for i := 1; i <= n; i++ {
		idx := (cursor + i) % n
		first, size := utf8.DecodeRuneInString(items[idx])
		if size == 0 {
			continue
		}
		if unicode.ToLower(first) == target {
			return idx
		}
	}
	return cursor
}

func (m *Model) Autocomplete() {
	m.SqlInput.InsertString("\uF000")
	v := m.SqlInput.Value()

	m.SqlInput, _ = m.SqlInput.Update(tea.KeyMsg{Type: tea.KeyBackspace})

	r := []rune(v)
	pos := -1
	for i, r := range r {
		if r == '\uF000' {
			pos = i
			break
		}
	}

	if pos == -1 {
		return
	}

	text := m.SqlInput.Value()
	runes := []rune(text)
	if pos > len(runes) {
		pos = len(runes)
	}

	textUpToCursor := string(runes[:pos])
	textAfterCursor := string(runes[pos:])

	startIdx := strings.LastIndex(textUpToCursor, ";")
	currentQueryStart := textUpToCursor
	if startIdx != -1 {
		currentQueryStart = textUpToCursor[startIdx+1:]
	}

	endIdx := strings.Index(textAfterCursor, ";")
	currentQueryEnd := textAfterCursor
	if endIdx != -1 {
		currentQueryEnd = textAfterCursor[:endIdx]
	}

	currentQueryText := currentQueryStart + currentQueryEnd

	if len(m.TabMatches) > 0 {
		currentMatch := m.TabMatches[m.TabMatchIdx]
		if strings.HasSuffix(strings.ToUpper(textUpToCursor), strings.ToUpper(currentMatch)) {
			matchRunesLen := len([]rune(currentMatch))
			for i := 0; i < matchRunesLen; i++ {
				m.SqlInput, _ = m.SqlInput.Update(tea.KeyMsg{Type: tea.KeyBackspace})
			}

			m.TabMatchIdx = (m.TabMatchIdx + 1) % len(m.TabMatches)
			nextMatch := m.TabMatches[m.TabMatchIdx]

			m.SqlInput.InsertString(nextMatch)
			return
		}
	}

	m.TabMatches = nil

	isDelimiter := func(r rune) bool {
		return r == ' ' || r == '\n' || r == '\t' || r == ',' ||
			r == '(' || r == ')' || r == ';' || r == '`' || r == '"' ||
			r == '　' || r == '、' || r == '。' ||
			r == '=' || r == '<' || r == '>' || r == '+' || r == '-' || r == '*' || r == '/' || r == '!'
	}

	idx := strings.LastIndexFunc(textUpToCursor, isDelimiter)
	var lastWord string
	if idx == -1 {
		lastWord = textUpToCursor
	} else {
		_, size := utf8.DecodeRuneInString(textUpToCursor[idx:])
		lastWord = textUpToCursor[idx+size:]
	}

	if strings.Contains(lastWord, ".") {
		parts := strings.LastIndex(lastWord, ".")
		aliasOrTable := lastWord[:parts]
		colPrefix := lastWord[parts+1:]

		findCols := func(tableName string) bool {
			if cols, ok := m.TableColumns[strings.ToUpper(tableName)]; ok {
				if colPrefix == "*" {
					var allCols []string
					for _, c := range cols {
						allCols = append(allCols, aliasOrTable+"."+c)
					}
					m.TabMatches = append(m.TabMatches, strings.Join(allCols, ", "))
					return true
				}
				for _, c := range cols {
					if strings.HasPrefix(strings.ToUpper(c), strings.ToUpper(colPrefix)) {
						m.TabMatches = append(m.TabMatches, aliasOrTable+"."+c)
					}
				}
				return len(m.TabMatches) > 0
			}
			return false
		}

		if !findCols(aliasOrTable) {
			cleanText := strings.ReplaceAll(currentQueryText, "`", "")
			pattern := `(?i)(?:FROM|JOIN|,)\s+([^\s,()]+)\s+(?:AS\s+)?` + regexp.QuoteMeta(aliasOrTable) + `(?:\s|$|,|\))`
			re := regexp.MustCompile(pattern)

			matches := re.FindAllStringSubmatch(cleanText, -1)
			for i := len(matches) - 1; i >= 0; i-- {
				match := matches[i]
				if len(match) >= 2 {
					tableName := match[1]
					if strings.Contains(tableName, ".") {
						tParts := strings.Split(tableName, ".")
						tableName = tParts[len(tParts)-1]
					}
					if findCols(tableName) {
						break
					}
				}
			}
		}
	} else {
		prefix := strings.ToUpper(lastWord)
		for _, word := range m.AutocompleteDict {
			if strings.HasPrefix(strings.ToUpper(word), prefix) {
				m.TabMatches = append(m.TabMatches, word)
			}
		}
	}

	if len(m.TabMatches) > 0 {
		m.TabMatchIdx = 0

		l := len([]rune(lastWord))
		for i := 0; i < l; i++ {
			m.SqlInput, _ = m.SqlInput.Update(tea.KeyMsg{Type: tea.KeyBackspace})
		}
		m.SqlInput.InsertString(m.TabMatches[0])
	}
}

func (m *Model) ExecuteSQL(queries []string) tea.Cmd {
	// rawInput := m.SqlInput.Value()
	// queries := strings.Split(rawInput, ";")
	var output render.MyStringBuilder
	cnt := 0

	for _, q := range queries {
		query := cleanQuery(q)
		if query == "" {
			continue
		}
		cnt++
		// Resolve past any leading WITH (CTE) clause to the terminal statement,
		// since MySQL 8+ supports writable CTEs like `WITH t AS (...) UPDATE ...`
		// and a plain "starts with WITH" check would let that slip through in
		// read-only mode.
		qUpper := effectiveStatementUpper(query)

		isAllowed := m.Configs[m.ConfigCursor].ReadWrite
		if !isAllowed {
			allowedCommands := []string{"SELECT", "SHOW", "DESC", "EXPLAIN"}
			for _, cmd := range allowedCommands {
				if strings.HasPrefix(qUpper, cmd) {
					isAllowed = true
					break
				}
			}
		}
		nowStr := time.Now().Format("2006-01-02 15:04:05.000")
		header := lipgloss.NewStyle().Foreground(lipgloss.Color("36")).Render("--- Result [" + nowStr + "]: [" + strconv.Itoa(cnt) + "] " + query + " ---")
		output.WriteStrings("\n", header, "\n")

		if !isAllowed {
			output.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render("Error: Read-only mode. Restart with '-rw' flag to enable modifications.\n"))
			continue
		}

		res, err := database.ExecuteQuery(context.Background(), m.Conn, query)
		if err != nil {
			output.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render("Error: " + err.Error() + "\n"))
			continue
		}
		if isAllowed {
			if strings.HasPrefix(qUpper, "UPDATE") ||
				strings.HasPrefix(qUpper, "INSERT") ||
				strings.HasPrefix(qUpper, "DELETE") ||
				strings.HasPrefix(qUpper, "REPLACE") {
				m.TxPending = true
			}

			if strings.HasPrefix(qUpper, "COMMIT") ||
				strings.HasPrefix(qUpper, "ROLLBACK") ||
				strings.HasPrefix(qUpper, "CREATE") || // Implicit Commit
				strings.HasPrefix(qUpper, "DROP") || // Implicit Commit
				strings.HasPrefix(qUpper, "ALTER") || // Implicit Commit
				strings.HasPrefix(qUpper, "TRUNCATE") { // Implicit Commit
				m.TxPending = false
			}
		}
		formatted := render.Format(res, m.OutputFormat)
		output.WriteString(formatted)
	}

	if output.Len() == 0 {
		return nil
	}

	if m.Configs[m.ConfigCursor].Tee != "" {
		f, err := os.OpenFile(m.Configs[m.ConfigCursor].Tee, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return tea.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render("Error: Failed to open output file: " + err.Error()))
		}
		defer f.Close()

		if _, err := f.WriteString(ansiRegex.ReplaceAllString(output.String(), "")); err != nil {
			return tea.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render("Error: Failed to write to file: " + err.Error()))
		}
	}

	var cmds []tea.Cmd
	lines := strings.Split(output.String(), "\n")
	for i, line := range lines {
		if i == len(lines)-1 && line == "" {
			continue
		}
		cmds = append(cmds, tea.Println(line))
	}
	return tea.Sequence(cmds...)
}

var (
	ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
)

func GenQueries(text string) []string {
	result := []string{}

	for _, q := range scanSQL(text, true) {
		cq := strings.TrimSpace(q)
		if cq != "" {
			result = append(result, cq)
		}
	}
	return result
}

func effectiveStatementUpper(query string) string {
	rest := query[skipLeadingCTEs(query):]
	return strings.ToUpper(strings.TrimSpace(rest))
}

func skipLeadingCTEs(query string) int {
	n := len(query)
	i := 0

	skipSpace := func() {
		for i < n && unicode.IsSpace(rune(query[i])) {
			i++
		}
	}
	readWord := func() string {
		start := i
		for i < n && (unicode.IsLetter(rune(query[i])) || query[i] == '_') {
			i++
		}
		return strings.ToUpper(query[start:i])
	}
	skipQuoted := func(q byte) {
		i++ // opening quote
		for i < n {
			if query[i] == '\\' && i+1 < n {
				i += 2
				continue
			}
			if query[i] == q {
				i++
				return
			}
			i++
		}
	}
	skipIdent := func() {
		if i < n && (query[i] == '`' || query[i] == '"') {
			skipQuoted(query[i])
			return
		}
		for i < n && (unicode.IsLetter(rune(query[i])) || unicode.IsDigit(rune(query[i])) || query[i] == '_') {
			i++
		}
	}
	skipParenGroup := func() bool {
		if i >= n || query[i] != '(' {
			return false
		}
		depth := 0
		for i < n {
			switch query[i] {
			case '(':
				depth++
				i++
			case ')':
				depth--
				i++
				if depth == 0 {
					return true
				}
			case '\'', '"', '`':
				skipQuoted(query[i])
			default:
				i++
			}
		}
		return true
	}

	skipSpace()
	start := i
	if readWord() != "WITH" {
		return 0
	}

	skipSpace()
	afterWith := i
	if readWord() != "RECURSIVE" {
		i = afterWith
	}
	skipSpace()

	for {
		skipIdent()
		skipSpace()
		if i < n && query[i] == '(' {
			if !skipParenGroup() {
				return start
			}
			skipSpace()
		}
		beforeAs := i
		if readWord() == "AS" {
			skipSpace()
		} else {
			i = beforeAs
		}
		if i < n && query[i] == '(' {
			if !skipParenGroup() {
				return start
			}
			skipSpace()
		} else {
			return start // malformed CTE body; fail closed
		}
		if i < n && query[i] == ',' {
			i++
			skipSpace()
			continue
		}
		break
	}
	return i
}

func cleanQuery(q string) string {
	return strings.TrimSpace(strings.Join(scanSQL(q, false), ""))
}

// scanSQL strips comments from text and, when split is true, splits it into
// statements on ';'. Unlike a plain strings.Split or regexp, it tracks
// quoted regions ('...', "...", `...`) so that ';', '#', '--' and '/*'
// inside string literals or quoted identifiers are left untouched.
//
// Comment rules follow MySQL/MariaDB: '#' and '-- ' (double dash followed by
// whitespace or end of input) run to end of line; '/* ... */' is replaced by
// a single space so adjacent tokens don't merge. All delimiters are ASCII, so
// scanning byte-by-byte is safe for multi-byte UTF-8 text.
func scanSQL(text string, split bool) []string {
	var (
		stmts []string
		cur   strings.Builder
		n     = len(text)
	)

	for i := 0; i < n; {
		c := text[i]
		switch {
		case c == '\'' || c == '"' || c == '`':
			start := i
			i++
			for i < n {
				if text[i] == '\\' && c != '`' && i+1 < n {
					i += 2
					continue
				}
				if text[i] == c {
					i++
					break
				}
				i++
			}
			// A doubled quote ('') simply closes and reopens the literal,
			// which this loop handles naturally on the next iteration.
			cur.WriteString(text[start:i])

		case c == '#' || (c == '-' && i+1 < n && text[i+1] == '-' &&
			(i+2 == n || unicode.IsSpace(rune(text[i+2])))):
			for i < n && text[i] != '\n' {
				i++
			}

		case c == '/' && i+1 < n && text[i+1] == '*':
			end := strings.Index(text[i+2:], "*/")
			if end < 0 {
				i = n
			} else {
				i += 2 + end + 2
			}
			cur.WriteByte(' ')

		case c == ';' && split:
			stmts = append(stmts, cur.String())
			cur.Reset()
			i++

		default:
			cur.WriteByte(c)
			i++
		}
	}
	return append(stmts, cur.String())
}

func HasImplicitCommitDDL(queries []string) bool {
	for _, query := range queries {
		uq := strings.ToUpper(query)
		if strings.HasPrefix(uq, "ALTER") ||
			strings.HasPrefix(uq, "DROP") ||
			strings.HasPrefix(uq, "CREATE") ||
			strings.HasPrefix(uq, "TRUNCATE") ||
			strings.HasPrefix(uq, "RENAME") {
			return true
		}
	}
	return false
}
