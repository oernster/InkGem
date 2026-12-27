package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"inkgem/internal/application"
	"inkgem/internal/ui/theme"
)

// Front draws the front page: a tile for each subject with a drawing of its own
// (FR-001).
func (p *Painter) Front(of application.FrontPage) atlas.Drawn {
	const edge, namePx, underPx, aside = 4, 50, 31, 12
	s := p.over(p.HeadedOver(p.Name(), application.Subtitle))
	for i, subject := range application.Subjects {
		t := s.g.Front[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		switch subject {
		case application.Gemstones:
			p.gemstonesTile(s, t.Art, of.Gemstones)
		case application.Minerals:
			p.mineralsTile(s, t.Art, of.Minerals)
		case application.Light:
			s.lightTile(t.Art, of.Light)
		case application.Cut:
			s.cutTile(t.Art, of.Cut)
		case application.Crystals:
			s.crystalsTile(t.Art, of.Crystals)
		case application.Identify:
			s.identifyTile(t.Art, of.Identify)
		case application.Spectra:
			p.spectraTile(s, t.Art, of.Spectra)
		case application.Origins:
			p.originsTile(s, t.Art, of.Origins)
		case application.Treatments:
			p.treatmentsTile(s, t.Art, of.Treatments)
		case application.Collection:
			p.collectionTile(s, t.Art, of.Collection)
		}
		mid, room := t.Box.Min.X+t.Box.Dx()/2, t.Box.Dx()-aside
		s.Label(subject.String(), image.Pt(mid, t.NameY), room, namePx, canvas.SansBold, canvas.Middle)
		s.Label(subject.Under(), image.Pt(mid, t.UnderY), room, underPx, canvas.Sans, canvas.Middle)
		s.Spot(t.Box, atlas.Open, i)
	}
	return s.Along(atlas.Contents, atlas.Find, atlas.Bookmarks)
}
