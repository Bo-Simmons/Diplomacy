# Full-game graphical acceptance

Keep the existing France solo as a quick regression. The next scenario is a separate,
continuous game from the standard opening to a solo. Its purpose is to make decisive
orders visible, not to simulate competitive strategy. Never seed a midgame position.

## Anchor sequence: Belgium

| Turn | Scripted position and orders | Required reveal |
| --- | --- | --- |
| Spring 1901 | England: Liverpool to Yorkshire, London to North Sea. France: Paris to Picardy, Marseilles to Burgundy. Germany keeps an army in Munich. | All four staging moves succeed. |
| Fall 1901 | Yorkshire to Belgium by convoy; North Sea convoys. Brest fleet moves to English Channel. | English army occupies and controls Belgium; the convoy fleet remains at sea. |
| Spring 1902 | Belgium holds with support from North Sea. Picardy attacks with support from Burgundy. Channel holds. | Two against two: attack fails, supported hold succeeds, no retreat. |
| Fall 1902 | Repeat the defense. Channel now joins Burgundy in supporting Picardy to Belgium. Leave Holland free and uncontested. | Three against two: the move arrow has one +2 badge and two support lines; the French army dislodges the English army. |
| Fall retreats | England retreats Belgium to Holland. | Both armies retain their identities. France controls Belgium at the autumn ownership checkpoint. |
| Spring 1903 | Holland attacks Belgium with North Sea support. Burgundy supports Belgium to hold; Munich attacks Burgundy without support. Channel does not intervene. | Munich fails to enter Burgundy but cuts its support. Belgium falls two against one. Spring occupation alone does not transfer supply-center control. |

## Rest of the game

1. **Parallel theatre:** stage an equal-strength bounce in Galicia. Set up a convoy elsewhere and dislodge its convoying fleet: verify that the army stays put, distinct from a convoy that works. Script both a legal retreat and a retreat disband.
2. **Coasts and winters:** give a Mid-Atlantic fleet both Spain coast choices; draft north, revise to south, and verify the exact resolved slot. Record one winter build, one required disband, and one winter with no action due. Check unit and center totals after each adjustment.
3. **Finish:** after the tactical cases, script an uncontested route to a solo. Precompute expected autumn center counts from the actual preceding positions. Verify a sub-threshold autumn opens winter, the winning autumn declares the winner only after any retreats, its final snapshot remains inspectable, and attempting to open another phase is rejected.

## Test and playback contract

- Before recording, validate the entire order sheet against the real adjudicator. Pin each phase's expected orders, outcomes, affected unit locations, retreat obligations, and ownership changes. Missing orders must fail the test; checking only the outcomes returned is insufficient.
- Exercise the same scenario through the seat UI. Check private drafts in a second seat before reveal; after reveal, check the combined orders and support counts. Compare a historical snapshot with the later live board.
- Put a short statement of the tactical question before each key reveal. Record selection, draft, submission, and result at one board scale. Keep pause, single-step, speed, and next-reveal controls. A viewer should be able to see why Belgium held the first time and fell the second.
