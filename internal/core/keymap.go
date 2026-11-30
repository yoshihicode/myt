package core

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"myt/internal/config"
	"myt/internal/constant"
)

// Action name aliases, so the rest of the core package can refer to
// ActionXxx without importing the constant package everywhere. The
// canonical definitions live in internal/constant so the render package can
// reference the same names when building the help screen.
const (
	ActionQuit         = constant.ActionQuit
	ActionHelp         = constant.ActionHelp
	ActionClearScreen  = constant.ActionClearScreen
	ActionCursorUp     = constant.ActionCursorUp
	ActionCursorDown   = constant.ActionCursorDown
	ActionConfirm      = constant.ActionConfirm
	ActionBack         = constant.ActionBack
	ActionFocusNext    = constant.ActionFocusNext
	ActionFocusPrev    = constant.ActionFocusPrev
	ActionFormatCycle  = constant.ActionFormatCycle
	ActionRunQuery     = constant.ActionRunQuery
	ActionClearEditor  = constant.ActionClearEditor
	ActionReload       = constant.ActionReload
	ActionAutocomplete = constant.ActionAutocomplete
	ActionConfirmYes   = constant.ActionConfirmYes
	ActionConfirmNo    = constant.ActionConfirmNo
)

// actionOrder fixes the order actions are resolved in when building the
// reverse (key -> action) index, so a misconfigured file that binds the same
// key to two actions resolves deterministically rather than depending on Go
// map iteration order.
var actionOrder = []string{
	ActionQuit,
	ActionHelp,
	ActionClearScreen,
	ActionCursorUp,
	ActionCursorDown,
	ActionConfirm,
	ActionBack,
	ActionFocusNext,
	ActionFocusPrev,
	ActionFormatCycle,
	ActionRunQuery,
	ActionClearEditor,
	ActionReload,
	ActionAutocomplete,
	ActionConfirmYes,
	ActionConfirmNo,
}

// defaultKeyBindings mirrors myt's original hardcoded keybindings, so an
// empty/absent `keybindings:` section behaves exactly as before.
func defaultKeyBindings() config.KeyBindings {
	return config.KeyBindings{
		ActionQuit:         {"ctrl+c"},
		ActionHelp:         {"ctrl+h"},
		ActionClearScreen:  {"ctrl+l"},
		ActionCursorUp:     {"up"},
		ActionCursorDown:   {"down"},
		ActionConfirm:      {"enter"},
		ActionBack:         {"esc"},
		ActionFocusNext:    {"tab"},
		ActionFocusPrev:    {"shift+tab"},
		ActionFormatCycle:  {"ctrl+f"},
		ActionRunQuery:     {"ctrl+e"},
		ActionClearEditor:  {"ctrl+u"},
		ActionReload:       {"ctrl+r"},
		ActionAutocomplete: {"ctrl+space", "ctrl+@", "ctrl+n"},
		ActionConfirmYes:   {"y", "Y"},
		ActionConfirmNo:    {"n", "N"},
	}
}

// KeyMap resolves key presses to the logical action they trigger, merging
// user overrides from the config file over myt's defaults.
type KeyMap struct {
	bindings config.KeyBindings
	byKey    map[string]string
}

// NewKeyMap builds a KeyMap from the built-in defaults, with any actions
// present in overrides replacing their default key list.
func NewKeyMap(overrides config.KeyBindings) *KeyMap {
	bindings := defaultKeyBindings()
	for action, keys := range overrides {
		if len(keys) > 0 {
			bindings[action] = keys
		}
	}

	byKey := make(map[string]string)
	for _, action := range actionOrder {
		for _, key := range bindings[action] {
			byKey[key] = action
		}
	}

	return &KeyMap{bindings: bindings, byKey: byKey}
}

// Action returns the action bound to msg, or "" if the key isn't bound to
// anything (e.g. a plain letter used for jump-to-item navigation).
func (k *KeyMap) Action(msg tea.KeyMsg) string {
	return k.byKey[msg.String()]
}

// Is reports whether msg triggers the given action.
func (k *KeyMap) Is(msg tea.KeyMsg, action string) bool {
	return k.byKey[msg.String()] == action
}

// Display returns the keys bound to action formatted for the help screen,
// e.g. "Ctrl+H" or "Enter / Ctrl+H".
func (k *KeyMap) Display(action string) string {
	keys := k.bindings[action]
	labels := make([]string, len(keys))
	for i, key := range keys {
		labels[i] = displayKey(key)
	}
	return strings.Join(labels, " / ")
}

// DisplayAll returns every action's display string, keyed by action name,
// for screens (like Help) that need to show the currently configured keys.
func (k *KeyMap) DisplayAll() map[string]string {
	out := make(map[string]string, len(actionOrder))
	for _, action := range actionOrder {
		out[action] = k.Display(action)
	}
	return out
}

// displayKey title-cases a bubbletea key string (e.g. "ctrl+shift+h") into a
// more readable form ("Ctrl+Shift+H") for the help screen.
func displayKey(key string) string {
	parts := strings.Split(key, "+")
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, "+")
}
