# Standard board geometry

The paths and marker anchors in `standard.json` are adapted from the [classical map in godip v0.6.5](https://github.com/zond/godip/blob/v0.6.5/variants/classical/svg/map.svg), distributed with the [GNU General Public License v3](LICENSE-godip.txt). This derived geometry is distributed under that license. The original SVG includes additional layers and font data that are not embedded here.

Modified 2026-11-30: extracted playable paths and centers, mapped abbreviations to the platform's province and coast IDs, and added opening affiliations. Run `python tools/import_standard_geometry.py < map.svg` from the repository root to regenerate the JSON. The atlas rendering, markers and typography are separate from the geometry; the historical reference scan is not distributed.
