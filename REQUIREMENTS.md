# InkGem: Requirements

Written on 2026-12-26 from the user's plan of the same day. The user approved this
document and all 36 of its drawings the same day. Sections 3.8 and 3.9 were written again on 2026-12-27
from sources measured by then; the user approved them and their 70 drawings the same day.
FR-114 to FR-116 and their four drawings were added and approved on 2026-12-27.

## 1. Introduction

### 1.1 Purpose

A cabinet of gemstones and minerals for the reMarkable Paper Pro. It lets the reader go from
a gemstone to the mineral it is made of, from the mineral to its crystal and from the
crystal to what it does to light; it always says what kind of figure it shows, under which
conditions it holds and where it came from. The figures are built in, so they need no
network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Three phases. **All three phases are in scope.** Each phase ends in a release; work on the
next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Gemstones, Minerals, Light, Cut stones (a flat slice), Crystals, Identify, handwritten notes |
| 2 | 1.1.0 | Spectra, Origins (a map), Treatments (with inclusions and laboratory-grown stones), My collection |
| 3 | 1.2.0 | Cut stones in three dimensions, double refraction, polarised light and stones of more than one colour |

Version 1.3.0 adds the links from a gemstone's page to the other subjects (3.9, Links of a gemstone).

Won't this time:

- Links to InkMatter or InkCosmos: neither has to be there.
- Reading a crystal structure or a spectrum from a file of the reader's own.
- Downloads of newer data: newer data comes with a new version of the app.

Out of scope (decided, not deferred):

- Astrology, healing, birthstones or any power claimed for a stone.
- Saying that a stone is genuine, natural, untreated or from a place; grading or valuing it.
- Tests that harm a stone: scratching, acids or heat. No recipe for treating one.
- Naming a stone from a photograph.
- A value the source lacks or a wavelength outside a record's stated range.
- Text written or summarised by AI.
- Animation, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).
- Any change to the reMarkable system partition made by this application.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of InkGem, with a tile of its own on the front page |
| Kind | What stands behind a figure: Measured, Worked out (from a published equation), Schematic (a drawing that explains, not to scale), Quoted (a source's own words) or Yours (what the reader entered) |
| Mineral | A natural solid with a composition and a crystal structure of its own, such as corundum |
| Gemstone | A material cut or worn for its looks. It is a variety of a mineral (ruby), a mineral by its own name (spinel), a rock (lapis lazuli), a mineraloid (opal), organic (amber) or made (cubic zirconia) |
| Mineraloid | A natural solid with no crystal structure, such as opal |
| Laboratory-grown | The same material as the natural stone, made by people |
| Imitation | Another material that looks like the stone |
| Index | Refractive index: the speed of light in a vacuum over its speed in the stone, for one wavelength and one polarisation |
| Ordinary, extraordinary | The two indices of a stone whose crystal has one optic axis; they are two figures and never one |
| Birefringence | The largest difference between a stone's indices |
| Critical angle | The angle from the upright past which no light leaves the stone |
| Specific gravity | A density over that of water, a number with no unit |
| Structure | The places of the atoms in one cell of a crystal, as one published record gives them |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- refractiveindex.info database: <https://github.com/polyanskiy/refractiveindex.info-database>
- Crystallography Open Database: <https://www.crystallography.net/cod/>
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- InkMatter: REQUIREMENTS.md, the nearest app in shape
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)
- The mock-ups at the root, one per layout (`LAYOUT` and `PORTRAIT`): 
  `-FRONT`, `-GEMS`, `-GEM`, `-GEM-FIGURES`, `-COMPARE`, `-RANKED`, `-MINERALS`,
  `-MINERAL`, `-REFRACTION`, `-THROWN-BACK`, `-BY-COLOUR`, `-CUT`, `-SYSTEMS`,
  `-LATTICES`, `-STRUCTURES`, `-STRUCTURE`, `-IDENTIFY`, `-CANDIDATES`, each ending `-MOCKUP.svg`; for phases 2 and 3 a new `-FRONT`
  with `-SPECTRA`, `-BANDS`, `-ABSORPTION`, `-WHY-COLOUR`, `-SPECTRUM`, `-REFLECTED`,
  `-ORIGINS`, `-ORIGIN-STONE`, `-ORIGIN-PLACE`, `-FORMING`, `-TREATMENTS`, `-TREATMENT-LIST`,
  `-TREATMENT`, `-TREATMENT-PLAIN`, `-GROWN-WAYS`, `-GROWN`, `-IMITATIONS`, `-GROWN-OR-IMITATED`,
  `-INCLUSIONS`, `-INCLUSIONS-MORE`, `-INCLUSION`, `-STONE-TREATED`, `-COLLECTION`, `-MY-STONE`,
  `-COLLECTION-COPY`, `-SOLID`, `-SOLID-LIGHT`, `-CUTS`, `-TWO-RAYS`, `-DOUBLED`, `-POLARISERS`,
  `-COLOURS-ALONG`, `-COLOURS-TANZANITE`, `-COLOURS-LIST`; for the links of a gemstone's page `-GEM-LINKS`
  and `-GEM-ONE-LINK`

## 2. Overall description

### 2.1 Product perspective

An eighth AppLoad application beside InkBoard, Inkquirer, CurioVault, InkEpoch, WildFolio,
InkCosmos and InkMatter, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one
1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a rotation code on connecting
and on every turn.

The sources, measured on a computer on 2026-12-26:

| Source | What it gives | Measured |
|---|---|---|
| refractiveindex.info database, release v2026-05-24 | Refractive index against wavelength, with range, ray and paper | Diamond, corundum, quartz, chrysoberyl, spinel, fluorite, cubic zirconia, moissanite, rutile, strontium titanate, yttrium aluminium garnet, sphalerite, calcite, two glasses and air; the archive is pinned by SHA-256. It holds nothing for beryl, topaz, zircon, natural garnets, tourmaline, peridot, zoisite, opal, feldspar, jade or turquoise |
| Wikipedia's boxes on minerals | Formula, crystal system, hardness, specific gravity, indices, birefringence, cleavage, lustre and more | Of 50 gemstones, 47 have a formula, 48 a hardness, 46 a specific gravity and 47 an index, counting those that are their mineral's |
| G. F. Herbert Smith, Gem-Stones, 3rd edition, 1919 | The spread of colours from B to G for 17 stones; indices, birefringence, specific gravity and hardness | Its spreads agree with those worked out here for diamond, corundum, quartz and spinel; with the database it covers 36 of the 50 |
| Crystallography Open Database | Cell, symmetry and atom places | 20 of 22 structures tried have the density their mineral is known to have; spinel came out 4.5% light and the cubic zirconia file is of the pure compound, so neither is shown. Diamond's is built from its edge and symmetry, whose places leave nothing free. Ten more public domain files held impossible atoms or densities, so FR-063 checks every one |
| Wikimedia Commons | One photograph for each of 46 stones first tried | All 46 have one that may be passed on, with a named maker and at least 1000 pixels on its longer side; each was looked at |

For phases 2 and 3, measured on 2026-12-27:

| Source | What it gives | Measured |
|---|---|---|
| E. T. Wherry, The Microspectroscope in Mineralogy, 1915 | The dark bands of a stone in white light | 97 rows; seen by eye through a grain, so the limits vary with its thickness |
| Raman Open Database and Zenodo | Raman spectra | 47 records of 23 minerals: 34 from the first and 13 from the second. 42 agree on the strongest peak. None of corundum |
| USGS Spectral Library, version 7 | Light sent back against wavelength | 59 stones and minerals |
| Wikipedia and Wikidata | Places, ways of forming, treatments, growth, imitations, inclusions | 659 pairs of a gemstone and a place, 99 of them from Wikidata alone; 351 sentences on treatments, growth, imitations and inclusions |
| Wikimedia Commons | Photographs of treated and grown stones and of inclusions | 74, each looked at; four are under 1000 pixels on their longer side |
| Wikipedia's list in Pleochroism, each stone's article and Herbert Smith, 1919 | The colours a stone shows as it is turned | 48 gemstones have colours named, 38 are said to show no change; of the rest neither is said |
| Marcel Tolkowsky, 1919; C. Huygens, 1690; Herbert Smith, 1919 | Proportions of a brilliant; the split of a ray in calcite; indices and colours | Used as the checks of FR-090 and FR-091 |

Sources in the plan that were turned down are in Appendix A.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkGem"; its
  folder is `/home/root/xovi/exthome/appload/inkgem`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace`
  directive to the sibling folder; a piece a second app needs moves there rather than being
  copied. InkMatter's painter of crystals is the first of these.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from
  named versions of the sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on,
  commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name. Carats, specific
  gravity and Mohs' scale are shown where jewellers use them.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Photographs of gemstones read well on the panel, which does not show a stone's true colour | The user, on the tablet | The first build shown on the tablet |
| A-2 | One stone's 1,000 rays are followed within the 2 seconds of NFR-SPEED-001 | Confirmed by a timing run on the tablet on 2026-12-26: 7.2 ms, 7.8 ms at the longest | Done |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is
needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkGem shall show a front page with one tile for each subject in that release; a tap on a
tile opens its subject.
Acceptance: 1.0.0 shows six tiles, 1.1.0 ten.

**FR-002 Kind of figure** (Must, phase 1)
InkGem shall show on every subject's page the word Measured, Worked out, Schematic, Quoted or
Yours for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
InkGem shall name on every subject's page the source of its figures, words and pictures with
their licence; a photograph also names its maker.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkGem shall show the subject's
sources, their versions and licences, what they leave out and the conditions the figures
hold for.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkGem shall write "not known" in its place.
Acceptance: a stone with no dispersion given shows "not known", never 0.

**FR-006 Bookmarks** (Must, phase 1)
InkGem shall list the bookmarks, the latest first, offer "Keep this page" above them and a
cross on each that removes it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkGem shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkGem shall draw whatever is showing again in the landscape
layout for codes 1 and 2 and in the portrait layout for codes 0 and 3, keeping the stone,
the angles, the light, what was measured and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new
layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkGem starts, it shall show the front page. When the reader taps a subject's tile,
InkGem shall show the page that subject opens on. Until it is closed, the stone, the angles
and the light chosen stay as they were left.
Acceptance: close on emerald, open on the front page; leave Light at 20°, open it from its
tile and the angle is 20°.

**FR-010 Corner menu** (Must, phase 1)
InkGem shall offer in the shared corner menu: About these figures, About, Licence, Close
InkGem and Back.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkGem shall describe each gemstone and mineral with whole sentences of its Wikipedia
article, unchanged, taken from a revision whose number is recorded.
Acceptance: a test compares every built-in sentence with its recorded revision.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", InkGem shall show the Wikipedia article of what is
showing in the shared reader (its credits at the end) and keep it with its pictures.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-018 Words in English** (Must, phase 1)
If Wikimedia's record of a map or a drawing in an article says that its words are in another
language, then InkGem shall leave it out. An old map, a map with no words and a photograph
stay.
Acceptance: the article on sapphire shows no map in French; its photographs show.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkGem shall say on the page whether
Wi-Fi is needed, Wikipedia is busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first
time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters or figures on the shared keys, InkGem shall list the gemstones
and minerals that match: a name's word starting with them, another name of the stone or its
formula.
Acceptance: "beryl" lists beryl first and then its gemstones; "al2o3" lists corundum;
"olivine" lists peridot.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then InkGem shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one stone, mineral or structure, InkGem shall open
the shared notebook for it; everything written is listed from Bookmarks. A page about no one
of them offers no Notes.
Acceptance: a note on ruby is there after a restart; the list of gemstones has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then InkGem shall say so on the notebook's page and keep the ink on
the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

### 3.2 Phase 1: Gemstones

**FR-020 The gemstones** (Must)
InkGem shall show the gemstones in families, each with its photograph and name. A family is
the mineral or the group they belong to; the last three are rocks and mineraloids, organic
gems and stones made by people.
Acceptance: at least 60 gemstones; ruby and sapphire stand in one family.

**FR-021 A stone with no photograph** (Must; the failure path of FR-020)
If no photograph of a stone may be passed on, then InkGem shall show in its place the shape of
its crystal system; a stone that is not crystalline has the word for what it is instead. It never
shows a picture of another stone.
Acceptance: a test finds either a licensed photograph or that drawing for every gemstone.

**FR-022 One gemstone** (Must)
InkGem shall show on a gemstone's page its photograph, its words, what it is (a variety of a
named mineral, a mineral, a rock, a mineraloid, organic or made), its formula, crystal
system, hardness, specific gravity, indices, birefringence, dispersion and what gives it its
colour; the arrows go to the gemstones before and after it.
Acceptance: emerald says "a variety of beryl"; opal says "a mineraloid" and names no crystal
system.

**FR-023 Every figure** (Must)
When the reader taps "All its figures", InkGem shall list every figure held of the stone in
groups, each with its range, its conditions and what the source says beside it.
Acceptance: no figure held is left out; a test counts them.

**FR-024 Ranges stay ranges** (Must)
Where a source gives a range, InkGem shall show both ends; it shall write no single value for a
stone whose specimens differ.
Acceptance: beryl's hardness shows 7.5 to 8.

**FR-025 A figure of the mineral** (Must)
Where a figure held is that of the mineral and not of the gemstone, InkGem shall say "of" with
the mineral's name beside it.
Acceptance: emerald's cleavage says "of beryl" where only beryl's is given.

**FR-029 A figure that contradicts itself** (Must; the failure path of FR-023)
If a source's figure contradicts another of the same source or a measured record, then InkGem shall
show only the part that agrees and say what was left out. The command that builds the data shall
stop on a contradiction that has no ruling recorded for it.
Acceptance: emerald shows 1.564 to 1.602 without naming which is the ordinary index, since its
source names them the other way round from its optic sign; moissanite's 2.967 is not shown, the
measured records giving 2.69.

**FR-026 Side by side** (Must)
When the reader taps Compare, InkGem shall show two to four gemstones side by side, each row
one figure with its unit and conditions; a stone with two indices says so and is never given one
value for both.
Acceptance: emerald, ruby, diamond and tanzanite in both layouts.

**FR-027 Ranked by a figure** (Must)
When the reader taps Rank and chooses hardness, specific gravity, index, birefringence or
dispersion, InkGem shall list the gemstones by it with a bar on a scale; a range is drawn as
one. The scale of hardness says that its steps are an order and not equal.
Acceptance: diamond is first by hardness; a stone with no value stands in a count at the foot.

**FR-028 Hard is not tough** (Must)
InkGem shall say on the ranking by hardness that hardness is resistance to a scratch and not to
a blow.
Acceptance: inspection of the golden images.

### 3.3 Phase 1: Minerals

**FR-030 The minerals** (Must)
InkGem shall list the minerals its gemstones are made of, with others beside them that explain
them (graphite beside diamond), each with its formula, crystal system and gemstones.
Acceptance: beryl's row names emerald and aquamarine; diamond and graphite both say C.

**FR-031 One mineral** (Must)
InkGem shall show on a mineral's page its words, formula, class, crystal system, space group,
habit, cleavage, fracture, lustre, streak, hardness, specific gravity and optical figures; its
gemstones, each of which a tap opens; buttons to its structure and to Light where they are
held.
Acceptance: corundum leads to ruby, to its structure and to its measured index.

**FR-032 Jade is two** (Must)
InkGem shall hold jadeite and nephrite apart, each with the figures of its own mineral.
Acceptance: Find on "jade" lists both.

### 3.4 Phase 1: Light

**FR-040 One ray** (Must)
InkGem shall draw one ray meeting the flat surface of a stone in air, going in or coming out,
with its angles measured from the upright, the ray that goes on and the ray thrown back, each
as thick as the share of the light it carries. The arrows change the angle and the
wavelength.
Acceptance: from diamond at 589.3 nm and 20° inside, 55.77° outside and 19.8% thrown back.

**FR-041 No way out** (Must; the failure path of FR-040)
If the angle inside is past the critical angle, then InkGem shall draw only the ray thrown back
and say that no light leaves; for light going in it shall name no critical angle.
Acceptance: diamond at 589.3 nm gives 24.44°.

**FR-042 How much is thrown back** (Must)
InkGem shall draw the share thrown back against the angle, going in and coming out, for light
that is not polarised and for each of the two polarisations.
Acceptance: straight on, the share is ((n − 1)/(n + 1))²; the polarisation in the page falls to
0 at Brewster's angle.

**FR-043 By colour** (Must)
InkGem shall draw the index of up to three stones against the wavelength from their published
equations or tables, on scales of the same length, with the index at the wavelength chosen and
the spread between 430.8 nm and 686.7 nm.
Acceptance: diamond 2.4173 at 589.3 nm and a spread of 0.0444.

**FR-044 Outside the record** (Must; the failure path of FR-043)
If a wavelength lies outside a record's stated range, then InkGem shall draw no line there and
write "not measured there"; it never extends a curve.
Acceptance: a test asks each record for a wavelength just past each of its ends.

**FR-045 Whose index it is** (Must)
InkGem shall name beside every index the material that was measured, its temperature where given
and which ray it belongs to; where a coloured stone stands on the record of its mineral, it
shall say so.
Acceptance: ruby says "measured on colourless sapphire".

**FR-046 One index of two** (Must)
Where a stone has more than one index, InkGem shall say on every page that follows a ray that it
uses the ordinary one and that a real ray splits.
Acceptance: inspection of the golden images of sapphire and quartz.

### 3.5 Phase 1: Cut stones

**FR-050 A cut stone** (Must)
InkGem shall draw a stone as a flat slice with a table, crown, girdle and pavilion, follow rays
through it by FR-040's rules and draw the paths of a few, each as thick as the light it
carries. The arrows change the crown and pavilion angles, the table's width, the girdle's
thickness, the wavelength and the tilt of the light.
Acceptance: a stone's paths are the same each time for the same settings.

**FR-051 Where the light goes** (Must)
InkGem shall follow 1,000 rays spread evenly over the stone and give the share of their power
that leaves by the top, how much of that is within 30° of straight up, what is lost by the
bottom and sides, what is thrown back before going in and what was not followed to its end.
Acceptance: the shares add up to 100% within 0.01%; diamond at 34.5°, 40.75°, 57% and 3% sends
73.8% out by the top.

**FR-052 A shape that cannot be** (Must; the failure path of FR-050)
If a setting would make the outline cross itself or the stone vanish, then InkGem shall stop that
arrow there and draw it in grey.
Acceptance: a test over every end of every setting finds a closed outline with no crossing.

**FR-053 A slice is not a stone** (Must)
InkGem shall say on the page that a slice explains the angles, that it is not a real round
brilliant and that the shares are no grade.
Acceptance: inspection of the golden images.

**FR-054 Each colour** (Must)
When the reader taps "Each colour", InkGem shall draw one ray's path in red, green and violet
light, each at its own index.
Acceptance: in diamond the three leave at different angles; the words beside them give those.

### 3.6 Phase 1: Crystals

**FR-060 Seven systems** (Must)
InkGem shall draw one cell of each of the seven crystal systems with the rule for its edges and
angles and gemstones that belong to it.
Acceptance: seven cells; quartz stands under trigonal.

**FR-061 Fourteen lattices** (Must)
InkGem shall draw the fourteen Bravais lattices, each with a cell and its points; it shall say that a
crystal's system and its lattice are two things.
Acceptance: fourteen cells; a test counts each one's points.

**FR-062 Real structures** (Must)
InkGem shall list the structures it holds and draw each from its published record: its cell with
every atom in it, seen from a corner or along an edge, one cell or more, with a key to the
elements, the lengths of the edges and the record's number and authors.
Acceptance: at least 18 structures; diamond's cell holds 8 atoms.

**FR-063 A structure is checked** (Must)
The command that builds the data shall refuse a structure whose density, worked out from its cell
and its atoms, lies more than 1.5% outside the published range of the mineral.
Acceptance: a test plants a wrong cell and sees it refused.

**FR-064 A model, not a photograph** (Must)
InkGem shall say on a structure's page that the balls show places and not sizes and by what rule
two are joined.
Acceptance: inspection of the golden images.

**FR-065 No structure held** (Must; the failure path of FR-062)
If no usable structure of a mineral is held, then InkGem shall show the cell of its crystal system
marked Schematic; it shall say that its atoms are not drawn.
Acceptance: a test finds one or the other for every mineral.

### 3.7 Phase 1: Identify

**FR-070 What was measured** (Must)
InkGem shall let the reader set what they measured of a stone: its index or indices, specific
gravity, birefringence, each with how far off it may be, whether it is singly or doubly
refracting and its colour. Each may be left out.
Acceptance: an index of 1.577 to 1.583 is held as that range.

**FR-071 What fits** (Must)
When the reader taps "What fits", InkGem shall list the gemstones with, for each measurement, one of
fits, conflicts or not known, beside the figure it was held against. Those with no conflict come
first, the most fits at the top.
Acceptance: index 1.580 ± 0.003 and specific gravity 2.72 ± 0.05 list emerald and aquamarine with no
conflict and glass with "not known" where its range is not given.

**FR-072 Not known excludes nothing** (Must)
If a gemstone has no figure for a measurement, then InkGem shall write "not known" and shall not
count it as a conflict.
Acceptance: a test over every gemstone with a missing figure.

**FR-073 A list is not a verdict** (Must)
InkGem shall say on the list that it is a short list to learn from, that these measurements do not
tell a natural stone from a laboratory-grown or treated one and that a laboratory settles it. It
shall show no probability.
Acceptance: inspection of the golden images; no percentage stands on the page.

**FR-074 Colour is no proof** (Must)
InkGem shall list a stone whose colour differs among those that fit, with "conflicts" beside the
colour; it shall never leave a stone out for its colour alone.
Acceptance: a colourless stone set to red still lists ruby and spinel first; topaz is on the
list.

**FR-075 Nothing measured or nothing fits** (Must; the failure path of FR-071)
If nothing was set, then InkGem shall ask for one measurement; if every gemstone conflicts, then it
shall say so and list those with the fewest conflicts.
Acceptance: an index of 3.5 shows the words.

### 3.8 Phase 2

Each subject is drawn in both layouts for the user's approval before it is built. FR-002 to
FR-005 and FR-011 to FR-017 hold for each.

#### Spectra

**FR-080 Colours taken away** (Must)
InkGem shall draw, for each gemstone and mineral E. T. Wherry looked at, the light it lets through from 400 to
720 nm with its dark bands. A faint band is lined, a wavelength the paper says nothing of is grey and the
conditions of the paper stand on the page.
Acceptance: 97 rows; ruby's bands stand at 680 nm and from 600 to 570 nm, emerald's at 640 and 620 nm, both faint; the
bands of both are marked as chromium's; alexandrite's band runs from 600 to 570 nm and its violet end is grey.

**FR-095 Laser light** (Must)
InkGem shall draw a Raman spectrum against the shift in cm⁻¹ with its strongest peaks marked, its record, laser, specimen
and temperature as far as the record states them.
Acceptance: quartz, record 3500272, has its strongest peak at 464.4 cm⁻¹; diamond's says that it is of a mixture
holding 5% diamond.

**FR-096 Light sent back** (Must)
InkGem shall draw the share of light a powder or a crystal sends back from 400 to 720 nm as the United States Geological
Survey measured it, with the sample's name and the instrument.
Acceptance: 59 stones and minerals; the word Measured stands on the page.

**FR-097 Kinds of spectrum stay apart** (Must)
InkGem shall never draw two kinds of spectrum on one scale.
Acceptance: a test over every page of spectra finds one unit on each axis.

**FR-098 Why this colour** (Must)
InkGem shall say what gives a gemstone its colour in whole sentences of its article.
Acceptance: ruby, emerald, blue sapphire and alexandrite each have theirs; 84 stones and minerals have one.

**FR-099 A record that disagrees** (Must; the failure path of FR-095)
If the strongest peak of a Raman record is far from the one the other records of that mineral share, then the command that builds
the data shall leave that record out.
Acceptance: 42 of the 47 records read are kept; a planted record is refused.

**FR-100 No spectrum held** (Must; the failure path of FR-080, FR-095 and FR-096)
If a stone has no spectrum of a kind, then InkGem shall say "not known" for that kind and draw no empty chart.
Acceptance: ruby and sapphire have no Raman spectrum; their pages say so.

#### Origins

**FR-081 Where gemstones are found** (Must)
InkGem shall draw a world map of the places its sources name for a gemstone, a mark for each place and a shade for a
country named without a place, with the sentence or the Wikidata item each rests on.
Acceptance: 117 gemstones have a mark, 20 a country only and 12 say "not known"; 529 places in 70 countries; amethyst
has 17 places.

**FR-101 A map is no proof** (Must)
InkGem shall say on every page with a map that it tells nothing of where one stone came from.
Acceptance: a test over every such page.

**FR-102 One place** (Must)
When the reader taps a mark, InkGem shall show the place, its country and every gemstone named there; where marks stand
too close to tap, a tap shows those marks larger.
Acceptance: Mogok lists 10 gemstones.

**FR-103 How gemstones form** (Must)
InkGem shall show nine ways a gemstone forms on one drawing marked Schematic, with the gemstones of each way and the
sentence that puts a stone there. A stone may have more than one.
Acceptance: 129 gemstones have a way; the other 20 say "not known".

#### Treatments, growth and inclusions

**FR-082 Treatments** (Must)
InkGem shall describe the treatments of gemstones in whole sentences of its sources: what each is, what it changes, how
lasting it is and the gemstones it is said of. Where no source says how lasting it is, the page says "not known".
Acceptance: 12 treatments lead to 43 stones and back; filling, bleaching and laser drilling say "not known" for how
lasting they are.

**FR-104 No recipe** (Must)
InkGem shall name no temperature, pressure, time or mixture for treating or growing a stone on its own pages of
treatments and growth.
Acceptance: a test finds no such figure in the sentences built in.

**FR-105 Ways of growing** (Must)
InkGem shall show seven ways of growing a stone, each with a drawing marked Schematic, its words, photographs where
held and the stones grown that way; it shall name the stones its source says have never been grown.
Acceptance: seven ways lead to 30 stones and back; agate and tanzanite stand under "Never grown".

**FR-106 Grown or imitated** (Must)
InkGem shall say that a grown stone is the same material and an imitation another; it shall show each imitation beside the
stone it stands in for, with the index and the specific gravity of both.
Acceptance: 60 pairs for 22 stones; a figure not held says "not known"; synthetic spinel and rutile say that the figures are
the natural mineral's.

**FR-107 Inclusions** (Must)
InkGem shall show the kinds of thing found inside a stone, each with its words, the stones it is said of and
photographs of it. Where no photograph of a kind may be passed on, it shows the stone and says so.
Acceptance: 19 kinds, 13 with photographs of their own; 48 photographs.

**FR-108 No test of a stone** (Must)
InkGem shall say on its pages of ways of growing, imitations, inclusions and one stone's treatments that nothing there is a
test of a stone.
Acceptance: a test over every such page.

#### My collection

**FR-083 My collection** (Must)
InkGem shall keep the reader's own stones on the tablet and list them with the name each was given, what it is said
to be, its mass and its outline at life size.
Acceptance: a stone 9.1 mm long is drawn 9.1 mm long on the panel within 0.2 mm; a stone is there after a restart and after
an update.

**FR-085 What a stone holds** (Must)
InkGem shall let the reader set a stone's name, where it came from, what it is said to be (one of the gemstones or not
known), its shape, length, width, depth and mass, the two indices, the specific gravity and the colour. The name and where it
came from are each written by hand or typed. Any of them may be left empty.
Acceptance: each is as entered after a restart, handwriting included.

**FR-086 Marked as the reader's** (Must)
InkGem shall mark every page of the collection "Yours" and say that InkGem has not checked what is on it.
Acceptance: inspection of the golden images.

**FR-087 A figure that cannot be** (Must; the failure path of FR-085)
If a length, width or depth is not from 0.1 to 999.9 mm or a mass not from 0.01 to 99,999.99 ct, then InkGem shall not take it
and shall say what may be entered.
Acceptance: 0 and 1000 mm are refused with the words; what was there before stays.

**FR-088 What fits a stone of one's own** (Must)
When the reader taps "What fits" on a stone, InkGem shall open Identify with that stone's indices, specific gravity and
colour. While none of them is set, the button is grey and does nothing.
Acceptance: index 1.580, second index 1.586, specific gravity 2.72 and green list emerald among the stones nothing conflicts
with; what Identify held before is offered back.

**FR-089 Pages of notes for a stone of one's own** (Must)
InkGem shall keep pages written by hand for each stone of the collection, as FR-016 does for a gemstone.
Acceptance: two stones both said to be emerald have separate pages.

**FR-093 Removing a stone** (Must)
When the reader taps "Remove", InkGem shall name the stone and ask before removing it with its pages of notes.
Acceptance: answering No leaves both as they were.

**FR-094 Collection that cannot be saved** (Must; the failure path of FR-083 to FR-093)
If the collection cannot be saved, then InkGem shall say so, keep what was entered on the screen and log the reason. If the
file cannot be read at the start, then InkGem shall move it aside, keep it and say so.
Acceptance: with the folder read-only the words are shown; a damaged file is still there under its new name.

**FR-084 The collection can be copied** (Must)
When the reader taps "Copy my collection", InkGem shall write it as one web page at `/home/root/inkgem-collection.html`,
with every figure, the handwriting as drawn lines and the pages of notes, then name the file on the page. Nothing is sent
anywhere. If it cannot be written, then InkGem shall say so and leave the collection as it was.
Acceptance: the page opens in a browser with no network; the data within it, read back, gives the same stones.

### 3.9 Phase 3

Each subject is drawn in both layouts for the user's approval before it is built.

**FR-090 A cut stone in three dimensions** (Must)
InkGem shall draw 14 cuts from closed sets of flat facets, turned as the reader likes, with its facets named and counted. It
shall follow rays through every facet, draw the face the stone shows from above and give the same account of the light as
FR-051.
Acceptance: a round brilliant has 57 facets and a culet; the shares add up to 100% within 0.01%; the slice of FR-051 drawn out
into a long solid gives the same 73.8% out by the top.

**FR-109 A solid that cannot be** (Must; the failure path of FR-090)
If the facets of a cut leave a gap or repeat one another or if a setting cuts one away, then InkGem shall not draw that solid;
it shall stop that arrow there in grey.
Acceptance: a test plants each of the three and sees it refused; another tries every end of every setting.

**FR-110 An ideal shape** (Must)
InkGem shall say on every page of a solid that its shape is ideal, that it is no real stone and no grade and how the
light falls on it.
Acceptance: inspection of the golden images.

**FR-091 Two rays** (Must)
InkGem shall draw how a ray splits in a stone with one optic axis: both indices, both directions, both polarisations and how far
apart the two leave. The arrows change the angle of the axis.
Acceptance: Huygens' own figures for calcite give his 6° 40′ within half a minute of arc; at 45° the two part by 6.23° and
leave 10 mm of calcite 1.09 mm apart; at 0° and 90° they do not part.

**FR-111 Seen double** (Must)
InkGem shall show how far apart calcite and other stones with one optic axis set the two images of a line, ranked, beside a photograph.
Acceptance: the figures are FR-091's for the same thickness.

**FR-112 Between two polarisers** (Must)
InkGem shall show the share of light a stone passes between two crossed polarisers as it is turned, for a stone with one
index and for one with two.
Acceptance: the share follows sin² 2a: none at 0° and 90°, the most at 45°.

**FR-113 A stone with two optic axes** (Must; the failure path of FR-091)
If a stone has three indices, then InkGem shall list them and say that its rays are not drawn.
Acceptance: topaz shows three figures and no rays.

**FR-092 More than one colour** (Must)
InkGem shall show the colours a stone has along its axes in its source's words. A colour whose axis the source does not
name stands under a line that says its direction is not known.
Acceptance: iolite says X "pale yellow, green", Y "violet, blue-violet" and Z "pale blue"; tanzanite says "blue, violet and
burgundy" with its directions not known.

#### Links of a gemstone

**FR-114 What else is held of a stone** (Must)
On a gemstone's page InkGem shall show, over the buttons at its foot, a row with a button for each of these: why it has
its colour, its spectrum, where it is found and its treatments. Where only its colours as it is turned are held, the first is "Its
colours". The spectrum is what the stone takes out of light, else the light it sends back, else its laser light.
Acceptance: emerald has all four; of 149 gemstones 75 lead to why, 24 to their colours, 72 to a spectrum, 147 to where they are
found and 77 to treatments; each opens a page about the stone it was tapped on.

**FR-115 The way back** (Must)
When the reader taps "The stone" on a page of spectra about one stone, InkGem shall show that stone's own page.
Acceptance: it is there on all five kinds of page for every stone held.

**FR-116 Nothing held** (Must; the failure path of FR-114 and FR-092)
If nothing is held of a kind, then InkGem shall leave out its button and share the row among the others.
Acceptance: taaffeite has "Where found" alone; iolite's colours have no "Why this colour"; every gemstone has one link or more.

### 3.10 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files; tests over every way a source writes a figure |
| NFR-ACCURATE-002 | Each index agrees with its record to every digit the record gives | Domain tests against the record's own table or its published values |
| NFR-ACCURATE-003 | The power of a ray before and after a surface is the same to one part in a million million | A domain test over every angle and every index held |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a worked-out angle shows two decimals at most and a share one | A test over every value shown |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme, as InkMatter's |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: rays and lines differ in their dashes or carry a name | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it identifies, grades or values a stone. The panel does not show a stone's
true colour. Both are said in About these figures.

### 3.11 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol through the shared module.

### 3.12 Data requirements

- **Gemstones:** what each is, the mineral it belongs to if any, its other names and its
  figures as the source writes them, with their form, conditions and the revision of the page.
- **Minerals:** the same, with class, system, space group and gemstones.
- **Indices:** each record's equation or table as its file gives it, its range, material,
  temperature, ray and paper.
- **Structures:** the cell and the atoms with how full each place is, the record's number, its
  authors and its density.
- **Photographs:** each with its maker, its page and its licence.
- **State kept on the tablet:** bookmarks, notes, the pens as last left, articles; from
  phase 2 the collection as well. They stay until the reader deletes them; no update removes them and
  there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| refractiveindex.info database | CC0 1.0 | Coefficients and tables, never a maker's own words beside them |
| Wikipedia | CC BY-SA 4.0 | Figures, sentences and articles, each from a recorded revision |
| Herbert Smith, 1919 | Out of copyright: the author died in 1953; listed as public domain in the USA | Its figures; the colours and sentences the pages quote |
| Wherry, 1915 | Public domain in the USA, where it was published | Its figures only, never its prose |
| Raman Open Database | Public domain | 34 records read |
| Zenodo | CC BY 4.0, record by record | 13 records read, each credited |
| USGS Spectral Library | Public domain | Reflectance |
| Wikidata | CC0 1.0 | Places and their positions |
| Natural Earth | Public domain | The map's land and borders |
| Crystallography Open Database | Public domain, file by file | A file is taken only where its own header says so: 29 of 148 read allow use "within the scientific community" only and are refused |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |

InkGem is not connected with any of them and uses no emblem of theirs.

### 4.2 Localisation

English only, in British spelling, with IUPAC's names of the elements. Find accepts "sulphur",
"color" and other American spellings where a name has one.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a list from Identify or a page of inclusions read as a
verdict on a stone; FR-072 to FR-074 and FR-108 answer it. The next is a figure lifted out of its
conditions; every value is compared with its source by a test and says what it was measured on.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| A first release of 30 to 50 entries | At least 60 gemstones | The sources held enough; InkMatter's first lists were found too short |
| Property pages, sources and treatments as tabs of a stone | One page, "All its figures" and the corner menu | As InkMatter; no row of tabs to miss with a finger |
| Five destinations with More | Six tiles on a front page | As the other apps |
| Data packs, downloaded and installed | Built into the app | As InkMatter: the tablet has the space and nothing can be half installed |
| Original articles | Wikipedia's own sentences and articles | No text written by AI |
| Restrained colours | Pure colours on white | Muted shades read as grey on this panel |
| Notes in the collection only | Notes by hand on every stone from the start | The shared notebook is ready |
| Spectrum files of the reader's own | Not planned | No way to bring a file in without a computer; the collection comes first |
| RRUFF's spectra | Not used; the Raman Open Database and Zenodo are | RRUFF's pages refused to be read, so no free licence was found |
| Every crystal in the database | Only those whose own file is public domain and passes the density check | Some files are narrower than the database's front page says |
| Jadeite's structure | Not shown | No file of it opened was free to pass on |
| Infrared spectra and diffraction angles | Not planned | The three kinds held already explain colour and structure |
| Pleochroism from measured absorption | The source's words | No free measurement along each axis was found |
| Cabochons in three dimensions | Not planned | The method follows rays through flat facets only |

## Appendix B: Open questions

| ID | Question | Answered by | Needed for |
|---|---|---|---|
| OQ-1 | The plan bars Mindat and the GIA as sources. Of the Wikipedia boxes read, 47 name Mindat among their references and 16 the GIA. The figures come under Wikipedia's licence and nothing is taken from those sites; may they be used? | Answered by the user on 2026-12-26: yes, they are used, credited to Wikipedia | FR-022 |
| OQ-2 | Five dispersions (spessartine, rhodolite, tsavorite, tanzanite, labradorite) stand only in a Wikipedia table taken from one book in copyright | Answered: they show as not known until a free source is found | FR-022 |
| OQ-3 | Spinel's record is 4.5% too light. Its atom places could be joined to the edge Wikipedia gives | Answered: no structure is shown, since a joined one is nobody's measurement | FR-060 |

## Appendix C: Traceability

The test that fails when the requirement breaks. Paths are under
`internal` unless they start with `cmd` or `tests`; the golden images are those of
`cmd/screenshot`: `TestTheScreensMatchTheirGoldens`.

| Requirement | Test |
|---|---|
| FR-001 | `application`: `TestTheSubjects`; `ui/layout`: `TestTheTilesAreThoseOfTheDrawings` |
| FR-002, FR-003 | `application`: `TestEachSubjectsPage`; `infrastructure/sources`: `TestThePhotographsAreCredited`; the golden images |
| FR-004 | `application`: `TestAboutTheseFigures`; `ui/app`: `TestTheMenu` |
| FR-005 | `application`: `TestAllItsFigures`, `TestMineralsWithLess` |
| FR-006 | `application`: `TestBookmarks`; `ui/app`: `TestBookmarks` |
| FR-007 | `application`: `TestABookmarkThatCannotBeSaved` |
| FR-008 | `ui/app`: `TestTheLightOpen`, `TestTheCutOpen`, `TestTheMineralsOpen`, `TestTheIdentifyOpen` |
| FR-009 | `application`: `TestOpensOnTheFrontPage`, `TestLightStaysAsItWasLeft` |
| FR-010 | `ui/app`: `TestTheMenu` |
| FR-011 | `infrastructure/packed`: `TestEverySentenceHasItsArticle`; `cmd/packgem` checks each against its revision |
| FR-012, FR-013 | the shared `ui/atlas/loop` tests |
| FR-018 | the shared `infrastructure/wikipedia`: `TestADrawingInAnotherLanguageIsLeftOut` |
| FR-014, FR-015 | `domain/gems`: `TestFind`; `application`: `TestFindingStones`, `TestNothingFound`; `ui/app`: `TestFinding` |
| FR-016 | `application`: `TestNotesOfLight`; the shared `application/atlas` tests |
| FR-017 | the shared `ui/writing`: `TestInkThatCannotBeSaved` |
| FR-020 | `application`: `TestTheFamiliesPage`, `TestHowFamiliesShareRows`; `infrastructure/packed`: `TestThePhotographs` |
| FR-021 | `application`: `TestWhatIsShownWithoutAPhotograph`; `domain/gems`: `TestWhatIsDrawnWithoutAPhotograph` |
| FR-022 | `application`: `TestEmeraldsPage`, `TestStonesThatAreNoCrystals` |
| FR-023 | `application`: `TestAllItsFigures` |
| FR-024 | `application`: `TestARangeHasBothEnds` |
| FR-025 | `application`: `TestWhoseAFigureIs` |
| FR-026 | `application`: `TestFourSideBySide`; `ui/app`: `TestSideBySide` |
| FR-027, FR-028 | `application`: `TestByHardness`, `TestEachRanking` |
| FR-029 | `application`: `TestWhatIsLeftOut`; `infrastructure/sources`: `TestAContradictionNeedsARuling` |
| FR-030 | `application`: `TestTheMineralsPage` |
| FR-031 | `application`: `TestCorundumsPage`, `TestEachGemstoneOfAMineralIsShown`; `ui/app`: `TestWhereAMineralLeads` |
| FR-032 | `application`: `TestTheTwoJades` |
| FR-040 | `application`: `TestOneRay`, `TestTheArrowsOfLight` |
| FR-041 | `domain/optics`: `TestNoWayOut`; `application`: `TestNoWayOut` |
| FR-042 | `domain/optics`: `TestNoPowerIsLostAtASurface`; `application`: `TestHowMuchIsThrownBack` |
| FR-043 | `application`: `TestByColour`, `TestChoosingStones` |
| FR-044 | `infrastructure/packed`: `TestNoRecordIsExtended`; `application`: `TestOutsideTheRecord` |
| FR-045, FR-046 | `application`: `TestWhoseIndexItIs` |
| FR-050, FR-053 | `application`: `TestACutStone`; the golden images |
| FR-051 | `domain/cut`: `TestWhereTheLightGoesInADiamond`, `TestNoLightIsLost` |
| FR-052 | `domain/cut`: `TestEveryOutlineIsWhole`; `application`: `TestTheArrowsOfTheCut` |
| FR-054 | `application`: `TestEachColour`, `TestColoursThatCannotBeTold` |
| FR-060 | `application`: `TestTheSevenSystemsPage`; `domain/crystals`: `TestTheSevenSystemsEachKeepTheirRule` |
| FR-061 | `domain/crystals`: `TestTheFourteenLatticesHaveTheirPoints`; `application`: `TestTheFourteenLatticesPage` |
| FR-062 | `application`: `TestEachStructuresPage`, `TestHowAStructureIsSeen`; `domain/crystals`: `TestDiamondHoldsEightAtoms` |
| FR-063 | `domain/crystals`: `TestAWrongStructureIsRefused` |
| FR-064 | `application`: `TestBerylsPage`; the golden images |
| FR-065 | `application`: `TestAMineralWithNoStructure` |
| FR-070 | `application`: `TestWhatWasMeasured`, `TestTheArrowsOfAReading`, `TestTheNumberPad`; `ui/app`: `TestAFigureIsTyped` |
| FR-071 | `application`: `TestWhatFits`; `ui/app`: `TestTheListOpens` |
| FR-072 | `infrastructure/packed`: `TestNotKnownIsNeverAConflict`; `application`: `TestNotKnownIsNoConflict` |
| FR-073 | `application`: `TestNoVerdict` |
| FR-074 | `application`: `TestColourIsNoProof` |
| FR-075 | `application`: `TestNothingSetAndNothingFits` |
| FR-080 | `application`: `TestTheBandsOfRubyAndEmerald`, `TestChromiumIsSaidOfTwo`, `TestABandThatIsNotKnown`; `ui/app`: `TestTheBandsOpen` |
| FR-081 | `application`: `TestWhereGemstonesAreFound`, `TestWhatEachMarkRestsOn`; `cmd/packgem`: `TestEverySentenceNamesItsPlace` |
| FR-082 | `application`: `TestTreatmentsLeadToStonesAndBack`; `ui/app`: `TestTheTreatmentsLeadToTheStones`; `tests/fit`: `TestTheTreatmentsFit` |
| FR-083 | `tests/fit`: `TestAStoneIsDrawnAtLifeSize`; `infrastructure/collection`: `TestStonesAfterARestart`; `application`: `TestTheListOfMyStones` |
| FR-084 | `infrastructure/collection`: `TestACopyReadBack`, `TestACopyStandsAlone`, `TestACopyThatCannotBeWritten`; `application`: `TestCopyingMyCollection`, `TestACopyThatFails` |
| FR-085 | `application`: `TestWhatAStoneHolds`, `TestTypingOverHandwriting`; `infrastructure/collection`: `TestStonesAfterARestart`; `ui/app`: `TestAStoneIsEntered`, `TestWritingAStonesName` |
| FR-086 | `application`: `TestEveryPageIsYours`; the golden images |
| FR-087 | `domain/collection`: `TestWhatAFigureMayBe`; `application`: `TestAFigureOfAStoneThatCannotBe` |
| FR-088 | `application`: `TestWhatFitsAStoneOfMine`, `TestWhatIsOfferedBack` |
| FR-089 | `application`: `TestNotesOfMyStones`, `TestNotesLeftBehind` |
| FR-093 | `application`: `TestRemovingAStone`; `ui/app`: `TestTheButtonsOfAStone` |
| FR-094 | `application`: `TestAStoneThatCannotBeSaved`, `TestHandwritingThatCannotBeSaved`, `TestACollectionThatCannotBeRead`; `infrastructure/collection`: `TestAFileThatCannotBeRead`, `TestASaveThatFails` |
| FR-095 | `application`: `TestTheRamanSpectrumOfQuartz`, `TestTheMixtureWithDiamond`; `infrastructure/sources`: `TestNoPeakIsLostInThinning` |
| FR-096 | `application`: `TestTheLightMalachiteSendsBack`; `infrastructure/packed`: `TestTheSpectraHeld` |
| FR-097 | `application`: `TestEachAxisHasOneUnit` |
| FR-098 | `application`: `TestWhyAStoneHasItsColour`; `infrastructure/packed`: `TestTheSpectraHeld` |
| FR-099 | `infrastructure/sources`: `TestAPlantedRecordIsRefused`; `domain/spectra`: `TestARecordThatDisagrees` |
| FR-100 | `application`: `TestWhatIsNotHeldIsSaid`, `TestABandThatIsNotKnown` |
| FR-101 | `application`: `TestEveryMapSaysWhatItDoesNotTell` |
| FR-102 | `application`: `TestAPlace`; `ui/app`: `TestATapOnAMark`, `TestTheMapsComeCloser`; `tests/fit`: `TestEveryMarkIsTapped` |
| FR-103 | `application`: `TestTheNineWays`, `TestHowAGemstoneForms` |
| FR-104 | `infrastructure/packed`: `TestNoSentenceIsARecipe`; `domain/treatments`: `TestAFigureOfWhatItTakesIsFound` |
| FR-105 | `application`: `TestWaysLeadToStonesAndBack`; `ui/app`: `TestGrownAndImitated`; `tests/fit`: `TestTheWaysFit` |
| FR-106 | `application`: `TestWhatStandsInForAStone`; `tests/fit`: `TestTheImitationsFit` |
| FR-107 | `application`: `TestInclusions`; `infrastructure/packed`: `TestTheTreatmentsPhotographs`; `ui/app`: `TestTheInclusionsOpen` |
| FR-108 | `application`: `TestNothingIsATestOfAStone` |
| FR-090 | `domain/faceted`: `TestTheRoundBrilliant`, `TestEveryCutCloses`, `TestNothingIsLost`, `TestAgainstTheFlatSlice`; `application`: `TestTheSolid`, `TestTheLightInASolid`; `ui/app`: `TestTheSolidsOpen`; `tests/fit`: `TestSolidsFit` |
| FR-091 | `domain/tworays`: `TestHuygens`, `TestSparToday`, `TestSnellForBoth`; `application`: `TestTwoRays`, `TestTheWaysOfTheAxis`; `infrastructure/packed`: `TestTheStonesOfTwoRays`; `ui/app`: `TestTheTwoRaysOpen` |
| FR-092 | `application`: `TestTheColoursAlongEachDirection`, `TestColoursOfNoKnownDirection`, `TestTheListOfThoseThatChange`; `infrastructure/sources`: `TestTheColoursAreReadAsWritten`, `TestAColourNobodyNamesIsRefused`; `ui/app`: `TestTheColoursOpen`; `tests/fit`: `TestTheColoursFit` |
| FR-109 | `domain/faceted`: `TestASolidThatCannotBeIsRefused`, `TestEveryEndOfEverySetting`; `application`: `TestTheArrowsOfASolid` |
| FR-110 | `application`: `TestTheSolid`; the golden images |
| FR-111 | `application`: `TestSeenDouble`; `infrastructure/packed`: `TestThePhotographsOfLight` |
| FR-112 | `domain/tworays`: `TestCrossed`; `application`: `TestPolarisers` |
| FR-113 | `application`: `TestThreeIndices` |
| FR-114 | `application`: `TestTheLinksOfEveryGemstone`, `TestTheSpectrumLastLookedAt`; `ui/app`: `TestTheLinksOfAGemstone`; `tests/fit`: `TestEveryGemstoneFits` |
| FR-115 | `application`: `TestTheWayBackToTheStone`; `ui/app`: `TestTheLinksOfAGemstone` |
| FR-116 | `application`: `TestALinkThatLeadsNowhereIsLeftOut` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-ACCURATE-001 | `infrastructure/sources`: `TestAFigureAsItsBoxWritesIt`; making the data again gives the same files |
| NFR-ACCURATE-002 | `domain/optics`: `TestAnIndexIsItsRecords` |
| NFR-ACCURATE-003 | `domain/optics`: `TestNoPowerIsLostAtASurface` |
| NFR-COLOUR-001 | `ui/theme`: `TestOnlyPureHuesAndGreys` |
| NFR-LEGIBLE-001 | `tests/fit`; the shared sizes |
