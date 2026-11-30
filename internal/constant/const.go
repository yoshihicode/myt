package constant

type AppState int

const (
	AppStateConfig AppState = iota
	AppStatePassword
	AppStateDBSelect
	AppStateMain
	AppStateConfirmPrompt
)

type Focus int

const (
	FocusTable Focus = iota
	FocusColumn
	FocusEditor
)

// Action names for every key press that a user can rebind via the config
// file's `keybindings:` section. State-dependent behavior (what "back"
// actually does on a given screen) stays hardcoded; only which physical key
// triggers it is configurable.
const (
	ActionQuit         = "quit"
	ActionHelp         = "help"
	ActionClearScreen  = "clear_screen"
	ActionCursorUp     = "cursor_up"
	ActionCursorDown   = "cursor_down"
	ActionConfirm      = "confirm"
	ActionBack         = "back"
	ActionFocusNext    = "focus_next"
	ActionFocusPrev    = "focus_prev"
	ActionFormatCycle  = "format_cycle"
	ActionRunQuery     = "run_query"
	ActionClearEditor  = "clear_editor"
	ActionReload       = "reload"
	ActionAutocomplete = "autocomplete"
	ActionConfirmYes   = "confirm_yes"
	ActionConfirmNo    = "confirm_no"
)
