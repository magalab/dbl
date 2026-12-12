package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// stringSelection replaces pre-1.0 ui.Selection[string] with a zero-value safe set.
type stringSelection struct {
	items map[string]struct{}
}

func (sel *stringSelection) Has(key string) bool {
	if sel == nil || sel.items == nil {
		return false
	}
	_, ok := sel.items[key]
	return ok
}

func (sel *stringSelection) Add(key string) {
	if sel == nil {
		return
	}
	if sel.items == nil {
		sel.items = make(map[string]struct{})
	}
	sel.items[key] = struct{}{}
}

func (sel *stringSelection) Remove(key string) {
	if sel == nil || sel.items == nil {
		return
	}
	delete(sel.items, key)
}

func (sel *stringSelection) Clear() {
	if sel == nil {
		return
	}
	sel.items = nil
}

func (sel *stringSelection) Len() int {
	if sel == nil {
		return 0
	}
	return len(sel.items)
}

func (sel stringSelection) Clone() stringSelection {
	if len(sel.items) == 0 {
		return stringSelection{}
	}
	cloned := make(map[string]struct{}, len(sel.items))
	for k := range sel.items {
		cloned[k] = struct{}{}
	}
	return stringSelection{items: cloned}
}

// uiSignalBridge holds persistent 1.0 reactive signals for workbench state so
// retained widgets (inputs, splits, dialogs, checkboxes, selects) preserve
// identity and focus across UI updates while staying synchronized with Go fields.
type uiSignalBridge struct {
	revision  *ui.Signal[uint64]
	strings   map[*string]*ui.Signal[string]
	bools     map[*bool]*ui.Signal[bool]
	floats    map[*float32]*ui.Signal[float32]
	ints      map[*int]*ui.Signal[int]
	sorts     map[*ui.SortOrder]*ui.Signal[ui.SortOrder]
	treeDepth int
}

func (app *workbench) ensureSignals() {
	if app.signals.revision == nil {
		app.signals.revision = ui.NewSignal[uint64](0)
	}
	if app.signals.strings == nil {
		app.signals.strings = make(map[*string]*ui.Signal[string])
	}
	if app.signals.bools == nil {
		app.signals.bools = make(map[*bool]*ui.Signal[bool])
	}
	if app.signals.floats == nil {
		app.signals.floats = make(map[*float32]*ui.Signal[float32])
	}
	if app.signals.ints == nil {
		app.signals.ints = make(map[*int]*ui.Signal[int])
	}
	if app.signals.sorts == nil {
		app.signals.sorts = make(map[*ui.SortOrder]*ui.Signal[ui.SortOrder])
	}
}

// uiRevision subscribes the current reactive scope to workbench UI updates.
func (app *workbench) uiRevision() uint64 {
	app.ensureSignals()
	return app.signals.revision.Get()
}

// refreshUI synchronizes bound signals from backing struct fields and triggers
// reactive updates for dynamic subtrees.
func (app *workbench) refreshUI() {
	app.ensureSignals()
	for ptr, sig := range app.signals.strings {
		if ptr != nil && sig.Peek() != *ptr {
			sig.Set(*ptr)
		}
	}
	for ptr, sig := range app.signals.bools {
		if ptr != nil && sig.Peek() != *ptr {
			sig.Set(*ptr)
		}
	}
	for ptr, sig := range app.signals.floats {
		if ptr != nil && sig.Peek() != *ptr {
			sig.Set(*ptr)
		}
	}
	for ptr, sig := range app.signals.ints {
		if ptr != nil && sig.Peek() != *ptr {
			sig.Set(*ptr)
		}
	}
	for ptr, sig := range app.signals.sorts {
		if ptr != nil && sig.Peek() != *ptr {
			sig.Set(*ptr)
		}
	}
	app.signals.revision.Set(app.signals.revision.Peek() + 1)
}

// releaseWorkspaceSignals evicts pointer-keyed signals belonging to a closed
// queryWorkspace so the signal bridge maps do not grow unbounded over a session.
func (app *workbench) releaseWorkspaceSignals(ws *queryWorkspace) {
	if ws == nil {
		return
	}
	for _, ptr := range []*string{
		&ws.resultFilter,
		&ws.pageJumpInput,
		&ws.dataEditDraft,
		&ws.mysqlUserSearch,
		&ws.mysqlUserDraftName,
		&ws.mysqlUserDraftHost,
		&ws.mysqlUserDraftPassword,
		&ws.mysqlUserNewPassword,
		&ws.mysqlUserNewHost,
		&ws.postgresRoleSearch,
		&ws.postgresRoleDraftName,
		&ws.postgresRoleDraftPassword,
		&ws.postgresRoleNewPassword,
		&ws.postgresRoleMemberRole,
	} {
		delete(app.signals.strings, ptr)
	}
	for _, ptr := range []*bool{
		&ws.mysqlUserGrantOption,
		&ws.postgresRoleDraftLogin,
		&ws.postgresRoleDraftSuperuser,
		&ws.postgresRoleDraftCreateDB,
		&ws.postgresRoleDraftCreateRole,
		&ws.postgresRoleRevoke,
		&ws.postgresRoleGrantOption,
		&ws.postgresRoleMemberRevoke,
		&ws.postgresRoleMemberAdmin,
	} {
		delete(app.signals.bools, ptr)
	}
	for _, ptr := range []*float32{
		&ws.mysqlUserListWidth,
		&ws.mysqlUserEditorWidth,
		&ws.postgresRoleListWidth,
		&ws.postgresRoleEditorWidth,
	} {
		delete(app.signals.floats, ptr)
	}
	delete(app.signals.sorts, &ws.resultSort)
}

// updateUI runs fn on the window's main UI thread and refreshes reactive signals afterwards.
func (app *workbench) updateUI(fn func()) {
	if app.window == nil {
		return
	}
	app.window.Update(func() {
		fn()
		app.refreshUI()
	})
}

// dynamic renders fn inside a ui.Dynamic scope tracked by app.uiRevision().
func (app *workbench) dynamic(fn func()) {
	ui.Dynamic(func() {
		app.uiRevision()
		fn()
	})
}

func (app *workbench) sigString(ptr *string) *ui.Signal[string] {
	app.ensureSignals()
	sig, ok := app.signals.strings[ptr]
	if !ok {
		sig = ui.NewSignal(*ptr)
		app.signals.strings[ptr] = sig
	} else if sig.Peek() != *ptr {
		sig.Set(*ptr)
	}
	return sig
}

func (app *workbench) sigBool(ptr *bool) *ui.Signal[bool] {
	app.ensureSignals()
	sig, ok := app.signals.bools[ptr]
	if !ok {
		sig = ui.NewSignal(*ptr)
		app.signals.bools[ptr] = sig
	} else if sig.Peek() != *ptr {
		sig.Set(*ptr)
	}
	return sig
}

func (app *workbench) sigFloat(ptr *float32) *ui.Signal[float32] {
	app.ensureSignals()
	sig, ok := app.signals.floats[ptr]
	if !ok {
		sig = ui.NewSignal(*ptr)
		app.signals.floats[ptr] = sig
	} else if sig.Peek() != *ptr {
		sig.Set(*ptr)
	}
	return sig
}

func (app *workbench) sigInt(ptr *int) *ui.Signal[int] {
	app.ensureSignals()
	sig, ok := app.signals.ints[ptr]
	if !ok {
		sig = ui.NewSignal(*ptr)
		app.signals.ints[ptr] = sig
	} else if sig.Peek() != *ptr {
		sig.Set(*ptr)
	}
	return sig
}

func (app *workbench) sigSort(ptr *ui.SortOrder) *ui.Signal[ui.SortOrder] {
	app.ensureSignals()
	sig, ok := app.signals.sorts[ptr]
	if !ok {
		sig = ui.NewSignal(*ptr)
		app.signals.sorts[ptr] = sig
	} else if sig.Peek() != *ptr {
		sig.Set(*ptr)
	}
	return sig
}

func (app *workbench) textInput(ptr *string) *ui.TextInputElement {
	sig := app.sigString(ptr)
	return ui.TextInput(sig).OnChange(func() {
		*ptr = sig.Peek()
	})
}

func (app *workbench) textArea(ptr *string) *ui.TextAreaElement {
	sig := app.sigString(ptr)
	return ui.TextArea(sig).OnChange(func() {
		*ptr = sig.Peek()
	})
}

func (app *workbench) checkbox(ptr *bool, label string) ui.Element {
	sig := app.sigBool(ptr)
	return ui.Checkbox(sig, label).OnChange(func() {
		*ptr = sig.Peek()
		app.refreshUI()
	})
}

func (app *workbench) switchToggle(ptr *bool, label string) ui.Element {
	sig := app.sigBool(ptr)
	return ui.Switch(sig, label).OnChange(func() {
		*ptr = sig.Peek()
		app.refreshUI()
	})
}

func (app *workbench) selectInput(ptr *string, options []string) ui.Element {
	sig := app.sigString(ptr)
	return ui.Select(sig, options).OnChange(func() {
		*ptr = sig.Peek()
		app.refreshUI()
	})
}

func (app *workbench) autocompleteInput(ptr *string, suggestions []string) *ui.TextInputElement {
	sig := app.sigString(ptr)
	return ui.Autocomplete(sig, suggestions).OnChange(func() {
		*ptr = sig.Peek()
	})
}

func (app *workbench) splitHorizontal(ptr *float32, first, second func()) *ui.SplitElement {
	sig := app.sigFloat(ptr)
	ui.Effect(func() {
		*ptr = sig.Get()
	})
	return ui.Split(sig, first, second)
}

func (app *workbench) splitVertical(ptr *float32, first, second func()) *ui.SplitElement {
	sig := app.sigFloat(ptr)
	ui.Effect(func() {
		*ptr = sig.Get()
	})
	return ui.SplitVertical(sig, first, second)
}

func (app *workbench) dialog(ptr *bool, onDismiss func(), fn func(panel ui.Element)) {
	sig := app.sigBool(ptr)
	ui.Effect(func() {
		open := sig.Get()
		if !open && *ptr {
			*ptr = false
			if onDismiss != nil {
				onDismiss()
			}
			app.refreshUI()
		}
	})
	ui.Dialog(sig, func(panel ui.Element) {
		app.dynamic(func() {
			if !*ptr {
				return
			}
			fn(panel)
		})
	})
}

func measureTextWidth(text string, attrs ...s.Attr) float32 {
	if text == "" {
		return 0
	}
	layout := ui.ShapeText(text, s.Of(attrs...), 0)
	if layout == nil {
		return 0
	}
	return layout.Width
}

// treeItem renders an expandable or leaf row inside a connection tree using 1.0 primitives.
func (app *workbench) treeItem(label string, open *bool, children func()) ui.Element {
	c := ui.Current()
	theme := c.Theme()
	depth := app.signals.treeDepth
	var row ui.Element
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		row = ui.Row().Style(
			s.Width(s.Fill),
			s.MinHeight(26),
			s.Padding(2, 8, 2, theme.Space(1.5+4*float32(depth))),
			s.Gap(4),
			s.Align(s.Center),
			s.Radius(theme.Radius),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Cursor(s.CursorPointer),
		).Role(ui.RoleTreeItem).Children(func() {
			if open != nil {
				chevron := actionIcons["chevronRight"]
				if *open {
					chevron = actionIcons["chevronDown"]
				}
				toggle := ui.Box().Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
					ui.Icon(chevron).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
				})
				toggle.OnClick(func() {
					*open = !*open
					app.refreshUI()
				})
			} else {
				ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true))
			}
			ui.Text(label).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
		})
		if open != nil && *open && children != nil {
			app.signals.treeDepth++
			children()
			app.signals.treeDepth--
		}
	})
	return row
}
