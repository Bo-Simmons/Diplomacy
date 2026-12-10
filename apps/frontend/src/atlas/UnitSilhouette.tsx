// A single ink mass carries each profile at board scale. Sparse dry cuts appear on zoom.
const keyInk = "#363329";
const paper = "#eee4cd";

function Infantry({ ink }: { ink: string }) {
  return <g fill={ink}>
    {/* The grounded knee and the upright forward shin carry the pose at small sizes. */}
    <path d="M35 34 Q41 31 48 34 L51 38 Q59 36 64 37 Q69 38 67 44
      L62 56 L61 60 L64 62 Q69 62 71 64 L70 65 L57 65 Q54 64 55 60
      L57 55 L59 44 Q53 47 46 48 Q42 56 37 61 Q35 65 31 65
      L16 63 Q11 63 9 64 L6 63 L6 59 L10 51 Q11 50 13 52 L12 57
      L27 57 Q29 50 32 45 Q31 39 35 34Z"/>
    <g transform="matrix(1 0 -.14 1 5.6 0)">
    <path d="M36 18 Q39 13 44 12 L48 14 L48 21 L44 29 L46 36
      L49 40 Q46 43 40 43 L34 41 L29 41 Q30 34 32 30Z"/>
    {/* Rolled blanket, field pack and belt pouches. */}
    <path d="M29 17 Q27 14 30 12 L35 10 Q38 10 39 13 L38 16
      L34 18 L31 29 Q28 31 24 28 L25 21 Q25 18 29 17Z"/>
    <path d="M31 32 L36 33 L35 38 L30 37Z M37 33 L41 33 L41 37 L36 38Z"/>
    {/* Helmet, face in profile, and neck folded into the collar. */}
    <path transform="translate(7.3 2.3) scale(.86)" d="M45 8 Q45 2 50 1 Q56 0 59 5 L62 7 Q61 8 58 8
      L58 11 L60 13 L58 14 L57 17 Q56 18 53 17 L51 21
      L45 17 L48 13 L47 9 L43 10 Q42 9 45 8Z"/>
    {/* One arm folds back to the stock; the farther hand supports the fore-end. */}
    <path d="M45 17 Q49 16 51 21 L54 27 L65 22 L67 19 L71 18
      L72 20 L69 24 L66 25 L55 32 Q52 34 50 30 L44 23Z"/>
    <path d="M45 22 L52 19 L57 19 L73 16 L79 15 L80 14 L93 12
      L94 10 L95 10 L95 12 L99 11.5 L99 12.8 L80 16 L78 18 L64 20
      L60 22 L57 22 L54 24 L52 23 L46 26Z"/>
    <path d="M42 17 Q46 15 48 19 L48 24 L46 28 L53 24 L55 21
      Q57 19 59 21 L58 24 L55 26 L46 33 Q42 35 40 31 Q39 27 40 22Z"/>
    </g>
    <path fill="none" stroke={paper} strokeWidth=".75" opacity=".54" d="
      M50 8q4 -1 9 -1 M31 16l4 -2 M44 32q3 1 8 -3
      M47 43q6 -3 12 -3 M58 54l3 .7m-4 2l3 .7"/>
  </g>;
}

function Dreadnought({ ink }: { ink: string }) {
  return <g fill={ink} transform="translate(0 5) scale(1 .88)">
    {/* Sparse standing rigging, kept behind the solid profile. */}
    <path fill="none" stroke={ink} strokeWidth=".55" d="M9 38 L34 13 L46 36 M20 36 L34 17
      L68 23 L90 38 M38 32 L34 13 L68 18 L82 36 M56 35 L68 18 L76 35"/>
    <path d="M30 35 L33 23 L33.5 12 L34 9 L35 12 L35.5 23 L40 34 L38 34
      L34.5 25 L32 35Z M29 18.5 L39 18 L38 20 L30 20Z
      M63 35 L67.5 23 L68 15 L69 15 L69 24 L72 35 L70.5 35 L68 27 L65 35Z"/>
    <path d="M40 33 L39 21 Q42 20 44 21 L46 33Z M51 34 L50 22
      Q53 21 55 22 L57 34Z"/>
    <path d="M25 37 L26 33 L31 33 L31 29 L35 29 L35 27 L39 27 L39 30
      L42 31 L42 34 L61 34 L62 30 L67 30 L67 32 L71 33 L73 37Z"/>
    {/* Low barbettes and a long waterline distinguish the ship from a steamer. */}
    <path d="M8 38 L9 35 L13 34 L19 34 L21 36 L21 39Z M2 33 L13 34
      L13 35.5 L2 34.3Z M19 35 L20 32 L24 31 L29 32 L30 36Z
      M12 30.5 L24 32 L24 33 L12 31.7Z M76 37 L78 33 L84 33
      L87 35 L87 38Z M84 34 L96 32.8 L96 34 L85 35.5Z"/>
    <path d="M1 37 Q12 39 24 38 L25 36 L41 36 L42 37 L78 37
      Q90 37 99 34.5 L95 42 Q92 46 86 47 Q53 49 17 47
      Q8 46 4 43Z"/>
    <path fill="none" stroke={paper} strokeWidth=".72" opacity=".57"
      d="M9 41q36 4 76 -.7 M31 33h6 M41 23l.8 5 M52 24l.8 5"/>
  </g>;
}

export function UnitSilhouette({ fleet, ink }: { fleet: boolean; ink: string }) {
  const plateInk = `color-mix(in srgb, ${ink} 72%, ${keyInk})`;
  return fleet ? <Dreadnought ink={plateInk}/> : <Infantry ink={plateInk}/>;
}
