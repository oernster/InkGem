package application

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Explore the science of gemstones and minerals."

// Kinds of figure (FR-002).
const (
	measured  = "Measured"
	workedOut = "Worked out"
	schematic = "Schematic"
	quoted    = "Quoted"
	// yours are the reader's own, which Identify starts from.
	yours = "Your measurements"
	// ofYours are the reader's own stones (FR-086).
	ofYours = "Yours"
)

const (
	// notFor ends every subject's part of About these figures.
	notFor = "InkGem is for exploring. It cannot say that a stone is genuine, natural, untreated or from a place; it gives none a value."
)

// tile is what a subject's tile says: its name and a line under it.
type tile struct{ name, under string }

var tiles = [subjects]tile{
	Gemstones:  {"Gemstones", "from agate to zircon"},
	Minerals:   {"Minerals", "what stones are made of"},
	Light:      {"Light", "how a stone bends it"},
	Cut:        {"Cut stones", "where the light goes"},
	Crystals:   {"Crystals", "systems, lattices, atoms"},
	Identify:   {"Identify", "what fits your figures"},
	Spectra:    {"Spectra", "what gives a colour"},
	Origins:    {"Origins", "where they are found"},
	Treatments: {"Treatments", "changed, grown, copied"},
	Collection: {"My collection", "the stones you keep"},
}

func (s Subject) String() string { return tiles[s].name }

// Under is the line under the subject's name on its tile.
func (s Subject) Under() string { return tiles[s].under }

// FrontPage is what the drawings on the front page's tiles show.
type FrontPage struct {
	Gemstones  GemstonesTile
	Minerals   MineralsTile
	Light      LightTile
	Cut        CutTile
	Crystals   CrystalsTile
	Identify   IdentifyTile
	Spectra    SpectraTile
	Origins    OriginsTile
	Treatments TreatmentsTile
	Collection CollectionTile
}

// TheFront is the front page.
func (d *Desk) TheFront() FrontPage {
	return FrontPage{
		Gemstones: d.gemstonesTile(), Minerals: d.mineralsTile(), Light: d.lightTile(),
		Cut: d.cutTile(), Crystals: d.crystalsTile(), Identify: d.identifyTile(),
		Spectra: d.spectraTile(), Origins: d.originsTile(), Treatments: d.treatmentsTile(), Collection: d.collectionTile(),
	}
}
