# What each licence covers

InkGem's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkGem.

## Gemstones and minerals

`internal/infrastructure/packed/data/gems.json` holds figures and whole sentences of
Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. `cmd/packgem/gems.json` names each article with the
  number of the revision used; the article's history names who wrote it.
- **Changed here:** only the figures shown are kept and numbers are written one way. A figure
  that contradicts another is left out; the app says what was left out. Nothing within a
  sentence is changed.

You may use the file under CC BY-SA 4.0 alone, without the GPL.

The dispersions in it, seven pairs of indices in `optics.json` and some colours and sentences in
the app are from G. F. Herbert Smith, *Gem-Stones*, 3rd edition, 1919, as
[Project Gutenberg](https://www.gutenberg.org/ebooks/60990) has it. The book is in the public
domain in the USA; its author died in 1953.

## Photographs

The folder `gems` beside that file holds photographs from
[Wikimedia Commons](https://commons.wikimedia.org) and from the Smithsonian Institution's
National Museum of Natural History, each under its own licence: CC0, CC BY, CC BY-SA or the
public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence under the picture.
- **Changed here:** each is made smaller; some are cut to the stone. The grid of gemstones
  shows the middle of each.

You may use each under its own licence alone, without the GPL.

## Light and cut stones

`internal/infrastructure/packed/data/optics.json` is made from 36 records of the
[refractiveindex.info database](https://github.com/polyanskiy/refractiveindex.info-database),
release v2026-05-24, dedicated to the public domain under
[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

- **The measurements are by** the authors the file names beside each record; the app names
  them on its pages.
- **Changed here:** only the equation or the table of each record is kept, with its range,
  material, temperature and ray.

Six more pairs of indices in it are those of Wikipedia's articles, which the app names, under
CC BY-SA 4.0. The folder `photos` beside it holds two photographs from Wikimedia Commons, one CC0 and one in
the public domain; [SOURCES.md](SOURCES.md) names both.

The limits of the spectral colours are those of Wikipedia's
[Template:Spectral colors](https://en.wikipedia.org/w/index.php?title=Template:Spectral_colors&oldid=1371101177),
under CC BY-SA 4.0.

## Crystals

`internal/infrastructure/packed/data/structures.json` holds the places of atoms from 22 files
of the [Crystallography Open Database](https://www.crystallography.net/cod/), each placed in the
public domain by its own notice. Diamond is built from its edge and its symmetry as Wikipedia
gives them. The app names each file's number and authors on its page;
`cmd/packgem/structures.json` lists them. The kinds of symmetry and the densities they are
checked by are Wikipedia's, under CC BY-SA 4.0.

## Spectra

`internal/infrastructure/packed/data/spectra.json` holds, each under its own terms:

- **Dark bands:** E. T. Wherry, *The Microspectroscope in Mineralogy*, Smithsonian Miscellaneous
  Collections 65 no. 5, 1915, in the public domain in the USA.
- **Raman spectra:** the Raman Open Database, in the public domain. Zenodo records 10578499,
  7424573, 15669779 and 20521762, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/);
  the app names each record on its page.
- **Light sent back:** the United States Geological Survey's Spectral Library version 7, in the
  public domain.
- **Limits of the colours:** D. Malacara by way of Wikipedia, under CC BY-SA 4.0. So are the
  sentences on what gives a stone its colour and the colours a stone shows as it is turned.
- **Changed here:** the curves are thinned; no peak is lost.

## Origins

`origins.json` beside it holds sentences and positions of Wikipedia's articles, under
CC BY-SA 4.0, with facts and positions of [Wikidata](https://www.wikidata.org), under CC0 1.0.
`countries.bin` holds the borders of [Natural Earth](https://www.naturalearthdata.com), 1:50m,
version 5.1.2, in the public domain.

## Treatments

`treatments.json` holds sentences of 87 Wikipedia articles, under CC BY-SA 4.0, each from the
revision `cmd/packgem/treatments.json` names. The folder `treatments` beside it holds 71
photographs from Wikimedia Commons, each under its own licence as above;
[SOURCES.md](SOURCES.md) names each. The seven drawings of growing a stone are my own.

InkGem is not connected with any of these bodies and uses no emblem of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
