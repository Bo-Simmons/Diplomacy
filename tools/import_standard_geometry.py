"""Extract only playable paths and anchors from godip v0.6.5 classical/svg/map.svg on stdin."""
import json
import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MAP = ROOT / "apps/backend/internal/variant/data/standard/maps/standard.json"
OUT = ROOT / "apps/frontend/src/atlas/standard.json"
# The atlas uses these upstream abbreviations; the renderer uses canonical platform IDs.
codes = """
alb albania; ank ankara; apu apulia; arm armenia; bel belgium; ber berlin; boh bohemia;
bre brest; bud budapest; bul bulgaria; bur burgundy; cly clyde; con constantinople;
den denmark; edi edinburgh; fin finland; gal galicia; gas gascony; gre greece; hol holland;
kie kiel; lvp liverpool; lvn livonia; lon london; mar marseilles; mos moscow; mun munich;
nap naples; naf north_africa; nwy norway; par paris; pic picardy; pie piedmont; por portugal;
pru prussia; rom rome; ruh ruhr; rum rumania; ser serbia; sev sevastopol; sil silesia;
smy smyrna; spa spain; stp st_petersburg; swe sweden; syr syria; tri trieste; tun tunis;
tus tuscany; tyr tyrolia; ukr ukraine; ven venice; vie vienna; wal wales; war warsaw;
yor yorkshire; adr adriatic_sea; aeg aegean_sea; bal baltic_sea; bar barents_sea;
bla black_sea; eas eastern_mediterranean; eng english_channel; bot gulf_of_bothnia;
gol gulf_of_lyon; hel helgoland_bight; ion ionian_sea; iri irish_sea; mid mid_atlantic_ocean;
nat north_atlantic_ocean; nth north_sea; nrg norwegian_sea; ska skagerrak;
tys tyrrhenian_sea; wes western_mediterranean
"""
source_id = {name: code for code, name in (pair.split() for pair in codes.split(";"))}
# Opening affiliations are display data, not inferred from starting units or center control.
countries = {
    "austria": "boh bud gal tri tyr vie",
    "england": "cly edi lvp lon wal yor",
    "france": "bre bur gas mar par pic",
    "germany": "ber kie mun pru ruh sil",
    "italy": "apu nap pie rom tus ven",
    "russia": "fin lvn mos sev stp ukr war",
    "turkey": "ank arm con smy syr",
}
opening = {code: power for power, members in countries.items() for code in members.split()}
coasts = {"North Coast": "nc", "South Coast": "sc", "East Coast": "ec"}
svg = ET.parse(sys.stdin).getroot()
nodes = {e.get("id"): e for e in svg.iter() if e.get("id")}

def anchor(code):
    # The source uses the same small target glyph at each anchor. Its first move
    # is three units right and four below the center of the glyph.
    point = re.match(r"[mM]\s*([\d.]+)[ ,]+([\d.]+)", nodes[code+"Center"].attrib["d"])
    return [round(float(point[1])-3), round(float(point[2])-4)]

regions = []
for p in json.loads(MAP.read_text())["provinces"]:
    pid = p["id"]
    code = source_id[pid[2:]]
    shape = nodes[code]
    path = shape.get("d") or "M" + shape.attrib["points"].strip() + "Z"
    locations = {}
    for loc in p["locations"]:
        label = loc.get("label")
        locations[loc["id"]] = anchor(code + "/" + coasts[label] if label else code)
    regions.append(dict(id=pid, name=p["name"], code=code.upper(), path=path,
                        anchor=anchor(code), locations=locations, opening=opening.get(code,"")))
assert len(regions) == 75 and sum(len(r["locations"]) for r in regions) == 120
OUT.parent.mkdir(parents=True, exist_ok=True)
OUT.write_text(json.dumps(regions, separators=(",", ":")) + "\n", encoding="utf-8")
