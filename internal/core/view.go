package core

import (
	"myt/internal/constant"
	"myt/internal/render"

	"github.com/charmbracelet/lipgloss"
)

func (m *Model) View() string {
	var s render.MyStringBuilder
	keys := m.KeyMap.DisplayAll()

	if m.State == constant.AppStateConfig {
		return render.Config(m.Configs, m.ConfigCursor, m.ErrorMsg, keys)
	}

	if m.State == constant.AppStatePassword {
		return render.PasswordPrompt(m.PromptTarget, m.PasswordInput.View(), m.ErrorMsg, m.Configs[m.ConfigCursor].Name, keys)
	}

	if m.State == constant.AppStateDBSelect {
		return render.DbSelect(m.Databases, m.DBCursor, m.ErrorMsg, keys)
	}

	if m.ShowHelp {
		return render.Help(keys)
	}

	if m.State == constant.AppStateConfirmPrompt {
		return render.ConfirmPrompt(m.PromptTitle, m.PromptMsg, m.PromptYesMsg, m.PromptNoMsg, keys)
	}

	currentDB := ""
	if m.DBCursor < len(m.Databases) {
		currentDB = m.Databases[m.DBCursor]
	}
	width := m.ContentWidth()
	s.WriteStrings(render.HeaderBar(m.Configs[m.ConfigCursor].Name, currentDB, m.Configs[m.ConfigCursor].ReadWrite, width), "\n")
	schema := render.SchemaPanels(m.FocusPanel, m.Databases, m.Tables, m.Columns, m.DBCursor, m.TableCursor, m.ColumnCursor, width)
	s.WriteStrings(schema, "\n")

	query := render.QueryPanel(m.FocusPanel == constant.FocusEditor, m.OutputFormat, m.SqlInput.View(), m.Configs[m.ConfigCursor].ReadWrite, m.TxPending, m.Configs[m.ConfigCursor].Name, width)

	s.WriteStrings(query, "\n")
	footer := " [" + keys[constant.ActionHelp] + "] Help | [" + keys[constant.ActionFocusNext] + "] Switch Panel | [" +
		keys[constant.ActionRunQuery] + "] Run Query | [" + keys[constant.ActionBack] + "] Back"
	s.WriteStrings(lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(footer), "\n")

	return s.String()
}
