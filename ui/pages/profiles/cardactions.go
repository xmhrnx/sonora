package profiles

import (
	"strings"

	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/profiles"
)

// saveName stores the name typed and leaves editing.
func (cd *card) saveName() {
	if name := strings.TrimSpace(cd.name.Text()); name != "" {
		cd.c.Error(cd.c.Profiles.Update(cd.id, func(p *profiles.Profile) { p.Name = name }))
	}
	cd.editing = false
}

// transcript shows what is said in the profile, or how to find out.
func (cd *card) transcript(pr profiles.Profile) giode.Element {
	quote := giode.Styles{Color: "theme.secondary", FontSize: 13, LineHeight: 19, MaxLines: 2, TextOverflow: giode.TextOverflowEllipsis}
	switch {
	case pr.Transcript != "":
		return cardTranscriptText(pr, quote)
	case cd.filling:
		return transcribingLabel()
	case cd.c.CanFillTranscripts():
		return cardTranscriptRow(cd)
	}
	return missingTranscriber()
}
