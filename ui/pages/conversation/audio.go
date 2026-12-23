package conversation

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/mehran9675/sonora/internal/audio/decode"
	"github.com/mehran9675/sonora/internal/library"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/tr"
)

func (p *Page) recorded(path string) {
	if p.c.Page() != core.PageConversation || !p.downloaded() {
		os.Remove(path)
		return
	}
	title := tr.T("Recording {time}", "time", time.Now().Format("Jan 2, 15:04"))
	p.submit(false, path, title, true)
}

func (p *Page) start() {
	if !p.downloaded() || p.picking || (p.fileMode && p.source == "") {
		return
	}
	p.submit(!p.fileMode, p.source, p.title, false)
}

func (p *Page) submit(live bool, source, title string, discard bool) {
	c := p.c
	c.Player.Pause()
	awake := c.StayAwake(tr.T("Speech to speech"))
	c.Manager.Converse(p.rt, live, source, title, func(entry library.Entry, err error) {
		awake()
		if discard {
			os.Remove(source)
		}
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
