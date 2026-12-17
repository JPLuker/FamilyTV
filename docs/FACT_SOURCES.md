# Where the fun facts come from

Montessori ships two fact files in `backend/internal/server/`:

- `facts.json`: the 40 starter facts, with game questions in `quiz.json`.
- `library_facts.json`: 1,477 facts from the Montessori fun-fact library (December 2026 build). Only facts that were checked against a source are included.

Every fact names its source and links to it. A child's screen shows the source name; parents see the link under **Fun facts**.

## Library facts

| Source | Facts | License of the data | How it was checked |
|---|---|---|---|
| [mledoze/countries](https://github.com/mledoze/countries) (capitals, borders, languages, currencies, sizes) | 645 | ODbL 1.0 | Generated from the data, so each fact matches its row |
| [Periodic-Table-JSON](https://github.com/Bowserinator/Periodic-Table-JSON) (values from Wikipedia) | 289 | CC BY-SA 3.0 | Generated from the data |
| [python-us](https://github.com/unitedstates/python-us) (state capitals, statehood years, postal codes) | 165 | BSD 3-Clause | Generated from the data |
| [NASA Planetary Fact Sheet](https://nssdc.gsfc.nasa.gov/planetary/factsheet/) | 61 | NASA data, free to reuse with credit | Generated from the data |
| [World Bank population](https://data.worldbank.org/indicator/SP.POP.TOTL) | 15 | CC BY 4.0 | Generated from the data; each fact names its year |
| Hand-written facts, each checked against a page (mostly NASA Science and Wikipedia) | 302 | Original writing | Checked one by one; the page is the fact's link |

Facts are statements of fact and aren't covered by the data licenses themselves. The licenses above are listed so the credit travels with the library.

The library was written in the style of `VOICE.md` from JPLuker/InternalDesignGuidelines. The National Geographic Kids "5,000 Awesome Facts" books were used only to choose topics. No fact was copied from them.

## Facts left out

About 2,200 more library facts are written but not yet checked against a source. They stay out until they are. The checks so far found 32 facts that needed correcting and 2 that were wrong. Those were fixed or dropped before this list was built.

## Updating

1. Get a newer `fun-facts.json` from the fun-fact library build.
2. Run `python3 scripts/import-fact-library.py path/to/fun-facts.json`.
3. Run `go test ./...` in `backend/`. `TestStarterFactsAreValid` and `TestLibraryFactsShipWithStarters` catch a bad file.

Fact ids come from the library and stay the same between builds, so a fact a parent hid stays hidden and lesson steps keep pointing at the right fact. A fact whose wording was corrected keeps its id.
