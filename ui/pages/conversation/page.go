// Package conversation manages the desktop speech-to-speech page.
package conversation

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/audio/decode"
	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/library"
	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/internal/paths"
	"github.com/mehran9675/sonora/ui/components/logdialog"
	"github.com/mehran9675/sonora/ui/components/optionfield"
	"github.com/mehran9675/sonora/ui/components/picker"
	"github.com/mehran9675/sonora/ui/components/playerbar"
	"github.com/mehran9675/sonora/ui/components/segmented"
	"github.com/mehran9675/sonora/ui/components/statuspill"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/tr"
)

type Page struct {
	c      *core.Ctx
	scroll *giode.ScrollElement
	rt     *manager.Runtime
	fields map[*manager.Runtime][]*optionfield.Field
	engine *picker.Trigger
	mode   *segmented.Control
	player *playerbar.Bar
	logs   *logdialog.Dialog

	manage, license, settings *giode.ButtonElement
	install, eject, log       *giode.ButtonElement
	stop, pick, run           *giode.ButtonElement

	fileMode, picking, temporary bool
	source, title                string
}

func New(c *core.Ctx) *Page {
	p := &Page{c: c, fields: map[*manager.Runtime][]*optionfield.Field{}, player: playerbar.New(c), logs: logdialog.New()}
	p.mode = segmented.New([]segmented.Option{{Value: "live", Label: tr.Msg("Microphone")}, {Value: "file", Label: tr.Msg("Recording")}}, func() string {
		if p.fileMode {
			return "file"
		}
		return "live"
	}, func(mode string) { p.fileMode = mode == "file" })
	enginesPicker := picker.New(tr.Msg("Choose an engine"), p.items, func() string { return p.rt.Manifest().ID }, func(it picker.Item) { c.UseConversation(it.ID) })
	p.engine = p.trigger(enginesPicker.Open)
	p.controls()
	p.scroll = contentScroll(p)
	return p
}

func (p *Page) items() []picker.Item {
	var out []picker.Item
	for _, rt := range p.c.Manager.EnginesFor(engines.TaskConversation) {
		m := rt.Manifest()
		status, _ := statuspill.Describe(rt)
		out = append(out, picker.Item{ID: m.ID, Label: m.Name, Detail: m.Vendor + " · " + status})
	}
	return out
}

func (p *Page) selectRuntime() *manager.Runtime {
	c := p.c
	if job := c.Manager.Conversation; job != nil {
		return job.Runtime
	}
	if rt := c.Manager.Get(c.Settings.Get().ConversationEngine); rt != nil && rt.Manifest().Task == engines.TaskConversation {
		return rt
	}
	if ready := c.Manager.ReadyFor(engines.TaskConversation); len(ready) > 0 {
		return ready[0]
	}
	if all := c.Manager.EnginesFor(engines.TaskConversation); len(all) > 0 {
		return all[0]
	}
	return nil
}

func (p *Page) options() []*optionfield.Field {
	if fields, ok := p.fields[p.rt]; ok {
		return fields
	}
	m := p.rt.Manifest()
	store := p.c.OptionStore(m, nil)
	if m.ID == "personaplex" {
		detail := store.Detail
		store.Detail = func(id, value string) string {
			if id == "voice" && len(value) == 5 {
				if value[3] == 'F' {
					return tr.T("Female")
				}
				return tr.T("Male")
			}
			return detail(id, value)
		}
	}
	var fields []*optionfield.Field
	for _, opt := range m.Options {
		if opt.ID == "model" && len(opt.Choices) == 1 {
			continue
		}
		if opt.Scope != engines.ScopeSetup {
			fields = append(fields, optionfield.New(opt, store))
		}
	}
	p.fields[p.rt] = fields
	return fields
}

func (p *Page) downloaded() bool {
	m := p.rt.Manifest()
	if p.rt.State != manager.StateReady {
		return false
	}
	model := m.ModelOption()
	return model == nil || p.c.Manager.Downloaded(m.ID)[p.c.Manager.Values(m).String(model.ID)]
}

func (p *Page) setup() {
	rt := p.rt
	if !rt.Busy() {
		p.c.Setup(rt, func(err error) {
			if err != nil && !errors.Is(err, context.Canceled) {
				p.c.Error(err)
				p.logs.Show(rt)
			}
		})
	}
}

func (p *Page) start() {
	c := p.c
	if !p.downloaded() || p.picking || (p.fileMode && p.source == "") {
		return
	}
	c.Player.Pause()
	awake := c.StayAwake(tr.T("Speech to speech"))
	c.Manager.Converse(p.rt, !p.fileMode, p.source, p.title, func(entry library.Entry, err error) {
		awake()
		if errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			c.Error(err)
			return
		}
		if entry.File != "" {
			if c.Page() == core.PageConversation {
				c.Open(c.Library.Path(entry), entry.Text, entry.EngineName, true)
			}
			c.NotifyIfAway(tr.T("Generated"), entry.Text)
		}
	})
}

func (p *Page) pickFile() {
	if p.picking {
		return
	}
	p.picking = true
	var path, title string
	var temporary bool
	p.c.Background(func() error {
		f, err := p.c.PickFile(append([]string{"audio/*"}, decode.Extensions...), "")
		if err != nil {
			return err
		}
		defer f.Close()
		if file, ok := f.ReadCloser.(*os.File); ok && filepath.IsAbs(file.Name()) {
			path, title = file.Name(), filepath.Base(file.Name())
			return nil
		}
		// A portal may return only a stream. Keep the private copy for
		// subsequent replies until another recording replaces it.
		out, err := os.CreateTemp(core.PickedDir(), "conversation-*"+filepath.Ext(filepath.Base(f.Name)))
		if err != nil {
			return err
		}
		path, title, temporary = out.Name(), f.Name, true
		if title == "" {
			title = tr.T("Recording")
		}
		_, err = io.Copy(out, f)
		if err = errors.Join(err, out.Close()); err != nil {
			os.Remove(path)
		}
		return err
	}, func(err error) {
		p.picking = false
		if err != nil {
			p.c.Error(err)
			return
		}
		if p.temporary && p.source != path {
			os.Remove(p.source)
		}
		p.source, p.title, p.temporary = path, title, temporary
	})
}

func (p *Page) openLicense() { p.c.Error(paths.Open(p.rt.Manifest().Homepage)) }
