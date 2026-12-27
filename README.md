# InkGem

![One ray of light leaving a diamond in landscape: it bends far from the upright outside and part of it is thrown back inside, with the angles beside it](cmd/screenshot/testdata/inkgem-light-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](cmd/screenshot/testdata/inkgem-light-portrait.png).
The others are [a page of the gemstones](cmd/screenshot/testdata/inkgem-gemstones-landscape.png),
[every figure of emerald](cmd/screenshot/testdata/inkgem-gemstone-figures-landscape.png),
[four side by side](cmd/screenshot/testdata/inkgem-side-by-side-landscape.png),
[the hardest first](cmd/screenshot/testdata/inkgem-ranked-landscape.png),
[the minerals](cmd/screenshot/testdata/inkgem-minerals-landscape.png),
[corundum](cmd/screenshot/testdata/inkgem-mineral-landscape.png),
[diamond, sapphire and quartz by colour](cmd/screenshot/testdata/inkgem-light-by-colour-landscape.png),
[how much light is thrown back](cmd/screenshot/testdata/inkgem-light-thrown-back-landscape.png),
[a cut diamond](cmd/screenshot/testdata/inkgem-cut-landscape.png),
[its facets](cmd/screenshot/testdata/inkgem-cut-solid-landscape.png),
[the light in it](cmd/screenshot/testdata/inkgem-cut-solid-light-landscape.png),
[one ray that becomes two](cmd/screenshot/testdata/inkgem-two-rays-landscape.png),
[iolite's colours](cmd/screenshot/testdata/inkgem-colours-iolite-landscape.png),
[the seven crystal systems](cmd/screenshot/testdata/inkgem-crystals-landscape.png),
[beryl's atoms](cmd/screenshot/testdata/inkgem-structure-landscape.png),
[the colours stones take away](cmd/screenshot/testdata/inkgem-bands-landscape.png),
[where gemstones are found](cmd/screenshot/testdata/inkgem-origins-landscape.png),
[what is inside them](cmd/screenshot/testdata/inkgem-inclusions-landscape.png),
[a stone of one's own](cmd/screenshot/testdata/inkgem-my-stone-landscape.png),
[what was measured](cmd/screenshot/testdata/inkgem-identify-landscape.png) and
[what fits it](cmd/screenshot/testdata/inkgem-identify-fits-landscape.png). Grey boxes in them
stand where the app shows photographs.*

Explore the science of gemstones and minerals on the reMarkable Paper Pro.
Its figures and photographs are built in, so it needs no network.

> **Commercial licences available.** InkGem is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the figures, the photographs and
> Wikipedia's words keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes to wander through gemmology and crystallography.

## Who it is not for

- An unmodified tablet.
- Anyone who needs a stone identified, graded or valued: a gemmological laboratory
  does that.
- Anyone looking for the powers some claim for stones: there is none of that here.
- Anyone who wants handwriting turned into typed text: notes stay as ink.

## What it does

- **Gemstones:** 149 in 22 families, from diamond, ruby and emerald to red beryl, benitoite
  and painite. All but two have a photograph. Each has its formula, crystal system, hardness,
  specific gravity, indices, birefringence and dispersion; a button shows every figure held.
  Others lead to why it has its colour, its spectrum, where it is found and its treatments, as far as
  those are known.
- **Side by side and ranked:** put two to four gemstones next to each other or rank them all by
  a figure.
- **Minerals:** the 105 minerals behind them, by name or by crystal system, each with the
  gemstones made of it.
- **Light:** one ray meets the surface of a stone. Change the angle and the colour to see it
  bend, split off a part and be trapped inside; compare how three stones spread the colours.
- **Two rays:** see one ray become two in 19 stones such as calcite and zircon, why print seen
  through calcite is doubled and what a stone does between two polarisers.
- **Cut stones:** follow light through a slice of a cut stone. Change its angles and see how
  much comes back out of the top. A slice is not a real brilliant; the page says so.
- **Cuts in three dimensions:** 14 cuts from four sides, every facet named and counted, then the
  face each stone shows as light is followed through all its facets. Each is an ideal shape,
  no real stone and no grade.
- **Crystals:** the seven crystal systems, the fourteen lattices and the atoms of 23 minerals
  from two sides.
- **Spectra:** the colours a stone takes out of white light, the light it sends back, how a
  laser's light comes back from it and what gives it its colour.
- **More than one colour:** the colours that 48 gemstones, such as iolite and tanzanite, show as
  they are turned, direction by direction where that is known.
- **Origins:** a world map of 529 places in 70 countries where gemstones are found, with the
  sentence or record behind each, plus nine ways a gemstone forms. A map tells nothing of
  where one stone came from; the pages say so.
- **Treatments:** 12 ways stones are changed, seven ways they are grown, what is sold in their
  place and 19 kinds of thing found inside them. It gives no recipe and nothing in it is a
  test of a stone.
- **My collection:** keep your own stones. Write each one's name and where it came from by
  hand or type them, add its size, mass and figures and see its outline at life size.
  One button writes the collection as a web page on the tablet; nothing is sent anywhere.
- **Identify:** enter what you measured of a stone, such as its index and its specific gravity.
  Each gemstone fits, conflicts or is not known. It is a list to learn from, never a verdict.
- **Notes by hand:** write with the marker about any page of one thing, your own stones included.
- **Find** any stone by its name, another name or its formula: "beryl", "olivine" or "al2o3".
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what kind of thing it shows: Measured, Worked out, Quoted, Schematic or Yours. A figure
the source does not have is written "not known". The panel cannot show a stone's true
colour. About these figures, in the corner menu, gives the sources and what they leave out.

It asks for no account and uses no AI. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Gemstones and minerals | the data boxes and sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision |
| Photographs | [Wikimedia Commons](https://commons.wikimedia.org) and the Smithsonian's National Museum of Natural History; [SOURCES.md](SOURCES.md) names each maker |
| Dispersion, some indices and colours | G. F. Herbert Smith's [Gem-Stones](https://www.gutenberg.org/ebooks/60990), 1919 |
| Indices against colour | the published records in the [refractiveindex.info database](https://github.com/polyanskiy/refractiveindex.info-database) |
| Places of atoms | the [Crystallography Open Database](https://www.crystallography.net/cod/) |
| Spectra | E. T. Wherry's bands of 1915, the [Raman Open Database](https://solsa.crystallography.net/rod/), [Zenodo](https://zenodo.org) and the USGS Spectral Library |
| Places | Wikipedia, [Wikidata](https://www.wikidata.org) and the borders of [Natural Earth](https://www.naturalearthdata.com) |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

1. Back up your documents first: turning on developer mode erases the tablet.
   [Keep your documents](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#before-you-start-keep-your-documents)
   shows how to back them up and restore them afterwards.
2. Prepare the tablet with
   [SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md):
   developer mode, SSH, then xovi and AppLoad.
3. Clone this repository and run its build and deploy scripts. The shared module
   is fetched beside it automatically the first time.

With Go 1.26 installed and the tablet prepared:

```powershell
git clone https://github.com/oernster/InkGem.git
```

```powershell
Set-Location InkGem
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

On macOS and Linux:

```sh
git clone https://github.com/oernster/InkGem.git
cd InkGem
./build.sh
./deploy.sh <tablet address>
```

Then start InkGem from AppLoad. After a reMarkable software update, AppLoad
does not come back until xovi is set up again:
[After a reMarkable software update](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update)
gives the steps.

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Supporting the project

InkGem is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkGem" width="120"></a>

## Licence

© Oliver Ernster. InkGem's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The figures, the words and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
