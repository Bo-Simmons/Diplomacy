// Each row is a real seat's orders. Unlisted movement units hold;
// unclaimed builds are waived. No positions or outcomes are injected.
module.exports = [
  ["Spring movement 1901", {
    France:"brest>mid_atlantic_ocean paris>picardy marseilles>spain",
    England:"london>north_sea liverpool>yorkshire edinburgh>norwegian_sea",
    Germany:"berlin>prussia munich>bohemia kiel>helgoland_bight",
    Italy:"venice>tyrolia rome>apulia naples>ionian_sea",
    Austria:"budapest>serbia vienna>galicia trieste>albania",
    Russia:"warsaw>galicia", Turkey:"constantinople>bulgaria"
  }],
  ["Fall movement 1901", {
    France:"mid_atlantic_ocean>portugal picardy>belgium",
    England:"yorkshire:mvc:norway north_sea:convoy:yorkshire:norway",
    Austria:"albania>greece serbia:support:albania:greece", Turkey:"bulgaria>greece"
  }],
  ["Winter adjustments 1901",{France:"+brest:fleet +paris:army +marseilles:army"}],
  ["Spring movement 1902",{
    France:"belgium>holland brest>english_channel paris>burgundy marseilles>piedmont spain>gascony portugal>spain:nc",
    England:"north_sea>skagerrak",
    Austria:"serbia>bulgaria greece:support:serbia:bulgaria"
  }],
  ["Spring retreats 1902",{Turkey:"bulgaria>rumania"}],
  ["Fall movement 1902",{France:"holland>kiel english_channel>london burgundy>munich piedmont>venice spain>mid_atlantic_ocean"}],
  ["Winter adjustments 1902",{Germany:"-prussia -bohemia",Italy:"-apulia"}],
  ["Spring movement 1903",{France:"kiel>berlin munich>ruhr venice>rome london>north_sea mid_atlantic_ocean>irish_sea"}],
  ["Fall movement 1903",{France:"ruhr>holland rome>naples north_sea>denmark irish_sea>liverpool"}],
  ["Winter adjustments 1903",{}],
  ["Spring movement 1904",{France:"denmark>sweden liverpool>clyde naples>rome"}],
  ["Fall movement 1904",{France:"clyde>edinburgh"}],
];
