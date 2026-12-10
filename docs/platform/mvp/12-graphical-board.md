# Phase 4b: Graphical Board

The board is another view of the same game, not a second implementation of it. A seat should be able to inspect a province, distinguish its occupant from its supply-center controller, draft a legal move, and compare the result with a previous phase. Keep the form workflow usable without the map.

## Art direction and reference brief

Use a historical engraved atlas as a style reference: fine ink coastlines, restrained sea hatching, pale water, and readable serif labels. Let the active pieces, center markers, and selected orders carry the strongest contrast. Historical country borders, printed place names, watermarks, and painted regions are not board data.

For a reference scan, aim for **2500 x 2000 px** (5:4 landscape); **3000 x 2400 px** gives more detail for inspecting linework. A roughly 1500-pixel-wide image is enough to communicate style. Keep the original proportions. For a new decorative texture, 2500 x 2000 is a useful working canvas, not a required screen size. Use original or appropriately licensed production art; keep the reference's source and reuse terms if an asset will ship.

Frame the full playable area before adding decoration: leave room for the Atlantic and Barents Sea, North Africa and Tunis, and the eastern edge through Russia and Syria. Do not sacrifice a sea zone or shrink a playable coast to match the reference crop. Generated art may supply a paper or engraved texture, never province boundaries, game labels, pieces, or permanent political colors.

## Build sequence

1. **Territorial history.** Author the standard opening land affiliations as map data. Project province colors from resolved occupants using the [domain rule](03-domain-model.md#territorial-coloring-board-display). For games predating this feature, derive colors in phase order from the authored opening and available frozen positions, not from orders or today's board.
2. **Read-only board.** Author scalable vector paths in one coordinate system, keyed to the existing province IDs. Provide one selectable region per playable province, separate anchors for unit locations (including indexed coasts), and independent label and supply-center anchors. Draw non-playable regions for orientation but never make them order targets. Verify the geometry against the authored map before applying the atlas treatment; visual contact between shapes does not establish adjacency.
3. **Seat interaction.** Selecting a unit shows the seat's available actions. Highlight destinations from the backend's order choices and explicitly distinguish coasts wherever a fleet can choose between them. Map and form edit the same draft; selecting a province does not submit an order. Keep private draft arrows separate from revealed submissions. Use the same renderer for operator, seat, and historical views, with data from the corresponding read model.

## Acceptance examples

### Standard map themes

**Classic** is the engraved atlas. **Simplified** is a schematic tile board with
equal-sized land provinces, three-letter labels, and separate display positions
for supply centers and each unit location. The chosen theme is a local display
preference, not a game setting. Both presentations use the same province and
location IDs, seat-scoped actions, order overlays, and adjudication results.
Tile proximity communicates approximate geography, not legal adjacency.

- An Austrian fleet moves from Trieste to neutral Albania, then leaves for the Adriatic. Empty Albania stays Austrian-colored; the sea does not change color. Another power's successful occupation changes Albania's color, but viewing the earlier snapshot still shows Austria. A bounce into Albania changes nothing.
- A spring move into a foreign supply center may change the land fill before the center changes hands. Use three independent marks: province fill for territorial affiliation, a unit symbol for occupation, and a center marker for rules control. Give each an accessible text equivalent; color alone is not enough.
- Check all 75 playable province IDs and all 120 board-location anchors against the standard map. Spain's two coasts can be selected independently when legal; Switzerland and Corsica cannot be selected as destinations. A Budapest army never gets a Helgoland Bight target.
- At laptop width and when zoomed, labels and tokens stay aligned with the board. Verify keyboard selection or the equivalent form path, readable coast labels, and that map and form submit identical orders. The map must not expose another seat's pending orders.
