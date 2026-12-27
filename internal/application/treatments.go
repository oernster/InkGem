package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"inkgem/internal/domain/gems"
	"inkgem/internal/domain/treatments"
)

// TreatmentsView is a page of the subject. What is kept has its number, so a new one goes at
// the end.
type TreatmentsView int

const (
	WhatHappened TreatmentsView = iota
	AllTreatments
	OneTreatment
	AllWays
	OneWay
	StandIns    // for one stone
	ArticlesSay // what is said of each of those
	GrownOrImitated
	AllInclusions // those with photographs of their own
	MoreInclusions
	OneInclusion
	OneTreated // all that is told of one stone
	ByStone
	ImitatedStones
	TreatmentStones // all those of the kind showing
	WayStones
	InclusionStones
	treatmentsViews
)

// TreatmentsAt is where the reader is in the subject. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type TreatmentsAt struct {
	View TreatmentsView
	// Treatment, Way and Inclusion are the IDs of those last looked at, Stone that of the
	// stone; Imitated is the stone whose imitations are.
	Treatment, Way, Inclusion, Stone, Imitated string
	// Picture is which photograph of the kind showing is the first.
	Picture int
}

// ofKinds are the kinds that a page of one or of its stones is among and the ID it has there;
// none for any other page.
func (d *Desk) ofKinds(at *TreatmentsAt) (all []treatments.Kind, id *string) {
	switch at.View {
	case OneTreatment, TreatmentStones:
		return d.Treated.Treatments, &at.Treatment
	case OneWay, WayStones:
		return d.Treated.Ways, &at.Way
	case OneInclusion, InclusionStones:
		return d.Treated.Inclusions, &at.Inclusion
	}
	return nil, nil
}

// kind is the one showing; nil on any other page.
func (d *Desk) kind() *treatments.Kind {
	if all, id := d.ofKinds(&d.page.Treatments); id != nil {
		return &all[treatments.Find(all, *id)]
	}
	return nil
}

// told are the stones that anything is told of, by their names.
func (d *Desk) told() (out []*gems.Stone) {
	for i := range d.Stones.Stones {
		if s := &d.Stones.Stones[i]; d.Treated.Of(s.ID).Any() {
			out = append(out, s)
		}
	}
	slices.SortStableFunc(out, byName)
	return out
}

// imitated are the stones that something stands in for, in the order of the list.
func (d *Desk) imitated() (out []*gems.Stone) {
	for _, id := range d.Treated.Imitated() {
		out = append(out, d.Stones.Stone(id))
	}
	return out
}

// treatmentsTopic is the desk as this subject uses it.
type treatmentsTopic struct{ subject }

const whatHappened = "What happened to a stone"

func (t treatmentsTopic) Heading() string {
	if k := t.kind(); k != nil {
		return k.Name
	}
	const longest = 13 // letters of a name that the title has room for
	switch at := t.page.Treatments; at.View {
	case AllWays:
		return "Grown stones"
	case StandIns, ArticlesSay:
		name := gems.Within(t.Stones.Stone(at.Imitated).Name)
		if len(name) >= longest {
			name = "it"
		}
		return "What stands in for " + name
	case GrownOrImitated:
		return "Grown or imitated?"
	case AllInclusions, MoreInclusions:
		return "Inclusions"
	case OneTreated:
		name := t.Stones.Stone(at.Stone).Name
		if len(name) <= longest+3 {
			name += ": what is known"
		}
		return name
	case ByStone:
		return "By stone"
	case ImitatedStones:
		return "Imitated stones"
	case WhatHappened:
		return whatHappened
	}
	return Treatments.String()
}

func (t treatmentsTopic) Basis() string {
	if v := t.page.Treatments.View; v == AllWays || v == OneWay {
		return schematic
	}
	return quoted
}

func (t treatmentsTopic) Reading() string {
	if k := t.kind(); k != nil {
		return k.Article
	}
	return ""
}

func (t treatmentsTopic) Mend(p *Page) {
	at := &p.Treatments
	if at.View < 0 || at.View >= treatmentsViews {
		at.View = WhatHappened
	}
	if !slices.Contains(t.Treated.Imitated(), at.Imitated) {
		at.Imitated = t.Treated.Pairs[0].Stone
	}
	if at.View == OneTreated && (t.Stones.Stone(at.Stone) == nil || !t.Treated.Of(at.Stone).Any()) {
		at.View, at.Stone = ByStone, ""
	}
	pictures := 0
	if all, id := t.ofKinds(at); id != nil {
		if i := treatments.Find(all, *id); i >= 0 {
			pictures = len(all[i].Pictures)
		} else {
			*id = ""
			at.View = lost[at.View]
		}
	}
	if at.Picture < 0 || at.Picture >= pictures {
		at.Picture = 0
	}
}

// listOf is the list a page of one thing leads back to; the others lead to the opening page.
var listOf = map[TreatmentsView]TreatmentsView{
	WhatHappened: AllTreatments, OneTreatment: AllTreatments, OneWay: AllWays, StandIns: ImitatedStones, ArticlesSay: StandIns,
	OneInclusion: AllInclusions, OneTreated: ByStone, TreatmentStones: OneTreatment, WayStones: OneWay, InclusionStones: OneInclusion,
}

// lost is the list shown where a kept page's kind is not in the atlas any more.
var lost = map[TreatmentsView]TreatmentsView{
	OneTreatment: AllTreatments, TreatmentStones: AllTreatments, OneWay: AllWays, WayStones: AllWays,
	OneInclusion: AllInclusions, InclusionStones: AllInclusions,
}

func (t treatmentsTopic) Enter() { t.SeeTreatments(WhatHappened) }

func (t treatmentsTopic) Lead() {
	at := &t.page.Treatments
	of := treatments.Find(t.Treated.Inclusions, at.Inclusion)
	if at.View == OneInclusion && len(t.Treated.Inclusions[of].Pictures) == 0 {
		t.SeeTreatments(MoreInclusions)
		return
	}
	t.SeeTreatments(listOf[at.View])
}

// Step goes round the things of a page of one. The page between the grown and the imitated
// leads to a page of each and the two lists of inclusions to one another.
func (t treatmentsTopic) Step(n int) {
	at := &t.page.Treatments
	if all, id := t.ofKinds(at); id != nil {
		*id, at.Picture = all[round(treatments.Find(all, *id)+n, len(all))].ID, 0
		return
	}
	among := func(all []*gems.Stone, id string) string {
		return all[round(slices.IndexFunc(all, func(s *gems.Stone) bool { return s.ID == id })+n, len(all))].ID
	}
	switch at.View {
	case OneTreated:
		at.Stone = among(t.told(), at.Stone)
	case StandIns, ArticlesSay:
		at.Imitated = among(t.imitated(), at.Imitated)
	case GrownOrImitated:
		if n < 0 {
			t.OpenWay(len(t.Treated.Ways) - 1)
			return
		}
		t.OpenImitated(t.numbered(t.imitated()[0]))
	case AllInclusions, MoreInclusions:
		if at.View = MoreInclusions; n < 0 {
			at.View = AllInclusions
		}
	}
}

// round is place i among n in a ring.
func round(i, n int) int { return (i + n) % n }

func (t treatmentsTopic) Called() string {
	switch at := t.page.Treatments; at.View {
	case OneWay:
		return "Grown: " + t.kind().Name
	case OneInclusion:
		return "Inside: " + t.kind().Name
	case TreatmentStones, WayStones, InclusionStones:
		return "Stones: " + t.kind().Name
	case StandIns:
		return "Stands in for: " + t.Stones.Stone(at.Imitated).Name
	case ArticlesSay:
		return "What the articles say: " + t.Stones.Stone(at.Imitated).Name
	case OneTreated:
		return "What is known: " + t.Stones.Stone(at.Stone).Name
	case MoreInclusions:
		return "More inclusions"
	case ByStone:
		return "Treated, grown or imitated"
	}
	return t.Heading()
}

// Matter is the kind or the stone; a stone's notes are those of its own page.
func (t treatmentsTopic) Matter() (atlas.Thing, bool) {
	stone := func(id string) (atlas.Thing, bool) {
		if t.Stones.Stone(id).Gem {
			return t.on(Page{Subject: Gemstones, Gemstones: GemstonesAt{View: OneGemstone, Stone: id}}).topic(Gemstones).Matter()
		}
		return t.on(Page{Subject: Minerals, Minerals: MineralsAt{View: OneMineral, Mineral: id}}).topic(Minerals).Matter()
	}
	switch at := t.page.Treatments; at.View {
	case OneTreatment, TreatmentStones:
		return atlas.Thing{Key: "treatment/" + at.Treatment, Name: t.kind().Name, Sort: "Treatment"}, true
	case OneWay, WayStones:
		return atlas.Thing{Key: "way/" + at.Way, Name: t.kind().Name, Sort: "Way of growing"}, true
	case OneInclusion, InclusionStones:
		return atlas.Thing{Key: "inclusion/" + at.Inclusion, Name: t.kind().Name, Sort: "Inclusion"}, true
	case StandIns, ArticlesSay:
		return stone(at.Imitated)
	case OneTreated:
		return stone(at.Stone)
	}
	return atlas.Thing{}, false
}

// Entries are the kinds and what stands in for a stone without being one of the atlas's.
func (t treatmentsTopic) Entries() (all []atlas.Findable[Page]) {
	add := func(name, under string, at TreatmentsAt) {
		all = append(all, atlas.Findable[Page]{Name: name, Under: under, Page: Page{Subject: Treatments, Treatments: at}})
	}
	for _, k := range t.Treated.Treatments {
		add(k.Name, "Treatments: "+gems.Within(k.Line), TreatmentsAt{View: OneTreatment, Treatment: k.ID})
	}
	for _, k := range t.Treated.Ways {
		add(k.Name, "Grown stones: "+gems.Within(k.Line), TreatmentsAt{View: OneWay, Way: k.ID})
	}
	for _, k := range t.Treated.Inclusions {
		add(k.Name, "Inclusions: "+gems.Within(k.Line), TreatmentsAt{View: OneInclusion, Inclusion: k.ID})
	}
	said := map[string]bool{}
	for _, p := range t.Treated.Pairs {
		if p.Is == "" && !said[p.By] {
			said[p.By] = true
			add(p.By, "Imitations: stands in for "+gems.Within(t.Stones.Stone(p.Stone).Name), TreatmentsAt{View: StandIns, Imitated: p.Stone})
		}
	}
	return all
}

// ItsStones goes to all the stones of the kind showing, its page to itself again.
func (d *Desk) ItsStones() {
	d.SeeTreatments(map[TreatmentsView]TreatmentsView{OneTreatment: TreatmentStones, OneWay: WayStones, OneInclusion: InclusionStones}[d.page.Treatments.View])
}

// SeeTreatments goes to one of the pages of the subject.
func (d *Desk) SeeTreatments(v TreatmentsView) {
	d.page.Subject = Treatments
	d.page.Treatments.View, d.page.Treatments.Picture = v, 0
}

// OpenTreatment, OpenWay and OpenInclusion show the one in place i of the list.
func (d *Desk) OpenTreatment(i int) {
	d.SeeTreatments(OneTreatment)
	d.page.Treatments.Treatment = d.Treated.Treatments[i].ID
}

func (d *Desk) OpenWay(i int) {
	d.SeeTreatments(OneWay)
	d.page.Treatments.Way = d.Treated.Ways[i].ID
}

func (d *Desk) OpenInclusion(i int) {
	d.SeeTreatments(OneInclusion)
	d.page.Treatments.Inclusion = d.Treated.Inclusions[i].ID
}

// OpenTreated shows all that is told of the stone in place i of the atlas's, OpenImitated
// what stands in for it. Each is a button only where there is any.
func (d *Desk) OpenTreated(i int) {
	d.SeeTreatments(OneTreated)
	d.page.Treatments.Stone = d.Stones.Stones[i].ID
}

func (d *Desk) OpenImitated(i int) {
	d.SeeTreatments(StandIns)
	d.page.Treatments.Imitated = d.Stones.Stones[i].ID
}

// ShowPicture puts photograph i of the kind showing first.
func (d *Desk) ShowPicture(i int) { d.page.Treatments.Picture = i }

// ItsOwnPage goes to the page of the stone showing among the gemstones or the minerals.
func (d *Desk) ItsOwnPage() {
	id := d.page.Treatments.Stone
	if d.Stones.Stone(id).Gem {
		d.OpenGemstone(id)
		return
	}
	d.SeeMineral(id)
}
