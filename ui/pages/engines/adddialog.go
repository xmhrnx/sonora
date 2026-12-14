package engines

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/paths"
	"github.com/mehran9675/sonora/ui/components/overlay"
	"github.com/mehran9675/sonora/ui/components/segmented"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

// addDialog creates API and command engines and explains plugins.
type addDialog struct {
	c          *core.Ctx
	open       bool
	kind       string
	tabs       *segmented.Control
	mobileTabs *segmented.Control
	name       *input.Input

	forms map[string]*setupForm

	cancel, add, folder, reload *giode.ButtonElement
}

func newAddDialog(c *core.Ctx) *addDialog {
	d := &addDialog{c: c, kind: addAPI}
	selected, change := func() string { return d.kind }, func(v string) { d.kind = v }
	d.tabs = segmented.New([]segmented.Option{
		{Value: addAPI, Label: tr.Msg("Voice API")},
		{Value: addTranscribe, Label: tr.Msg("Transcription API")},
		{Value: addCommand, Label: tr.Msg("Command line")},
		{Value: addPlugin, Label: tr.Msg("Python plugin")},
	}, selected, change)
	d.mobileTabs = segmented.New([]segmented.Option{
		{Value: addAPI, Label: tr.Msg("Voice API")},
		{Value: addTranscribe, Label: tr.Msg("Transcription API")},
	}, selected, change)
	d.name = addDialogNameText()
	tr.Bind(func(s string) { d.name.Placeholder(s) }, "Name, e.g. “Kokoro server”")
	tr.Bind(func(s string) { d.name.Label(s) }, "Engine name")
	d.forms = map[string]*setupForm{}
	for k, a := range addKinds {
		d.forms[k] = newSetupForm(a.template("", ""))
	}
	outline := giode.Styles{Color: "theme.text", Background: "theme.border", BorderColor: "theme.border", FontSize: 13,
		Padding: giode.SymmetricInset(14, 9), BorderRadius: theme.RadiusSm + 2}
	primary := giode.Styles{BackgroundGradient: theme.Brand(90), Color: "#ffffff", FontSize: 13,
		Padding: giode.SymmetricInset(16, 9), BorderRadius: theme.RadiusSm + 2}
	d.cancel = addDialogCancelButton(outline, func() { d.open = false })
	d.add = addDialogAddButton(primary, d)
	d.folder = addDialogFolderButton(outline, func() { c.Error(paths.Open(paths.Sub("plugins"))) })
	d.reload = addDialogReloadButton(primary, func() {
		c.Manager.Reload()
		d.open = false
		c.Success(tr.T("Engines reloaded"))
	})
	tr.Bind(func(s string) { d.cancel.Label(s) }, "Cancel")
	tr.Bind(func(s string) { d.add.Label(s) }, "Add engine")
	tr.Bind(func(s string) { d.folder.Label(s) }, "Open plugins folder")
	tr.Bind(func(s string) { d.reload.Label(s) }, "Reload engines")
	overlay.Add(addEngineDialog(d))
	return d
}

func (d *addDialog) show() {
	d.name.SetText("")
	d.open = true
}

func (d *addDialog) submit() {
	name := strings.TrimSpace(d.name.Text())
	a := addKinds[d.kind]
	if name == "" {
		name = tr.T(a.name)
	}
	form := d.forms[d.kind]
	values := engines.Values{}
	for k, v := range form.values {
		values[k] = v
	}
	id := d.c.Manager.AddCustom(a.kind, name, values)
	d.forms[d.kind] = newSetupForm(a.template("", ""))
	d.open = false
	d.c.Success(tr.T("Added {name}", "name", name))
	if rt := d.c.Manager.Get(id); rt != nil {
		d.c.Manager.LoadVoices(rt, true)
	}
}

func (d *addDialog) content() giode.Element {
	els := []giode.Element{
		addDialogContentText(),
	}
	// Phones can't run local programs or Python, so only API servers
	// are offered there.
	if core.Mobile {
		els = append(els, d.mobileTabs.Element())
	} else {
		els = append(els, d.tabs.Element())
	}
	switch d.kind {
	case addPlugin:
		els = append(els,
			pluginInstructions(),
			addDialogContentBox(),
			pluginDocs(),
			addDialogContentRow(d),
		)
	default:
		help := map[string]string{
			addAPI:        tr.T("Connect to anything that speaks OpenAI's /v1/audio/speech API: OpenAI, Kokoro-FastAPI, LocalAI, the Audio8 server…"),
			addTranscribe: tr.T("Transcribe through anything that speaks OpenAI's /v1/audio/transcriptions API: OpenAI, Groq, a local Whisper server such as Speaches…"),
			addCommand:    tr.T("Run a text-to-speech program installed on this computer. Sonora fills in the placeholders and plays the WAV it writes."),
		}[d.kind]
		els = append(els,
			engineHelp(help),
			engineNameField(d),
		)
		for _, f := range d.forms[d.kind].fields {
			els = append(els, f.Element())
		}
		els = append(els, submitActions(d))
	}
	return addEngineForm(els)
}

func dialogStyle() giode.Styles {
	st := theme.Dialog()
	st.Padding = giode.UniformInset(24)
	return st
}
