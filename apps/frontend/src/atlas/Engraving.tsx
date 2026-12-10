// Artwork in plate coordinates. These ridges suggest terrain; neither they nor
// the engraved grid take part in province selection or movement.
const ridges = [
  [[552,997],[554,967],[565,944],[593,930],[632,929],[663,916],[700,922],[741,936],[776,946]],
  [[294,994],[326,997],[360,1004],[389,1010]],
  [[605,995],[632,1009],[665,1026],[686,1058],[721,1080],[740,1113],[766,1146]],
  [[771,861],[807,836],[849,831],[886,843],[931,860],[966,885],[982,917],[1010,944],[994,967],[957,975]],
  [[799,980],[831,1007],[851,1041],[869,1070],[891,1110],[916,1146]],
  [[622,452],[640,418],[650,384],[698,347],[726,309],[758,281],[791,237],[832,202],[864,154],[909,115]],
  [[346,559],[364,538],[386,518]], [[1400,973],[1435,989],[1474,1003],[1518,1017]],
  [[1060,1193],[1113,1190],[1172,1179],[1246,1186],[1303,1198],[1367,1174],[1422,1152]],
  [[56,1311],[102,1291],[149,1275],[202,1282],[256,1270],[320,1286],[368,1294]],
];

// Paired strokes, short on the lit slope and dense on the shaded slope.
// Generate once, not once per redraw, and never randomize a historical view.
function engraveRidges() {
  const strokes: string[] = [];
  for (const ridge of ridges) {
    for (let i = 1; i < ridge.length; i++) {
      const [x, y] = ridge[i - 1];
      const dx = ridge[i][0] - x, dy = ridge[i][1] - y;
      const length = Math.hypot(dx, dy);
      for (let step = 0; step < length; step += 3.1) {
        const t = step / length;
        const crest = 3.2 * Math.sin(step * 0.19 + i) + 1.7 * Math.cos(step * 0.41);
        const spread = (8 + 5 * Math.sin(step * 0.11 + i)) * (1 + 0.34 * Math.sin(step * 1.3));
        const point = (along: number, across: number) =>
          [(x + dx*t + (dx*along - dy*across)/length).toFixed(1),
           (y + dy*t + (dy*along + dx*across)/length).toFixed(1)].join(" ");
        strokes.push("M"+point(0,crest)+"Q"+point(-2,crest+4)+" "+point(3,crest+spread),
                     "M"+point(0,crest-2)+"l"+(-dy/length*-spread/2).toFixed(1)+" "+(dx/length*-spread/2).toFixed(1));
      }
    }
  }
  return strokes.join("");
}
const relief = engraveRidges();
// Generalized drainage for orientation, not navigable board edges.
const rivers = [
  // Rhine, Rhone, Loire, Seine and Po.
  "M610 922q-9 -8 -26 -3t-14 -27q6 -17 1 -33t-15 -28q-10 -8 -3 -24t-14 -26q-5 -16 -15 -21l-14 -9 M590 875q-6 -14 -19 -16 M604 825q-26 9 -47 3",
  "M577 928q-23 11 -38 2t-14 18q-6 13 -15 9t-9 15q6 15 -8 20l-6 12 M502 958q4 -11 1 -24",
  "M481 924q2 -20 -10 -30t-30 -2q-12 10 -30 1t-38 2 M455 914q6 -11 4 -21 M477 851q-14 -12 -35 -8t-27 -15q-11 -3 -19 -2",
  "M573 967q15 7 30 0t25 3q19 -4 30 2l15 -3 M610 945q-6 14 0 22 M637 947q-5 15 3 24",
  // Danube, Vistula and Dnieper.
  "M621 873q14 -8 27 -2t28 2q19 12 31 8t27 10q9 13 28 6t30 11q17 13 40 11t37 17q13 8 10 23t16 27q18 19 38 9t33 0q18 13 35 1t20 -24l20 -7 M758 927q7 -16 -6 -30 M866 886q-10 16 -4 29t9 25 M917 935q-13 18 -10 29t-12 21",
  "M829 804q12 -21 34 -26t25 -37q3 -15 -14 -25t-17 -30q0 -14 -14 -24 M926 725q-14 1 -36 17",
  "M1104 566q-13 23 -39 35t0 45q18 14 3 40t2 41q5 18 27 27t14 29q-12 17 -7 31t-17 28l-26 11 M1155 669q-36 5 -49 23t-40 14 M1000 654q21 20 42 19t30 14",
  // Volga and Don.
  "M1115 525q20 -20 46 -10t39 -9q19 -19 39 6t38 24q21 7 46 -6t40 10q17 17 9 42t13 38q18 15 9 39t14 39q21 10 18 28t21 33q19 12 33 33t42 25 M1210 569q18 -6 37 0t39 -5q19 -4 35 -28 M1444 521q-15 8 -25 31t-48 16",
  "M1250 651q9 15 1 35t13 34q14 9 3 24t4 24q13 14 0 26t-32 17q-12 4 -14 17 M1301 722q-19 0 -33 23",
].join(" ");
const columns = 12, rows = 10, width = 1524, height = 1357;

export function PlateFrame() {
  return <g className="plate-frame" aria-hidden="true" pointerEvents="none">
    <rect x="-44" y="-36" width="1612" height="1450" fill="#f7f1e3"/>
    <rect x="-25" y="-20" width="1574" height="1397" fill="#ebe3cc" stroke="#4d493e" strokeWidth="3"/>
    <rect x="-19" y="-14" width="1562" height="1385" fill="none" stroke="#746c55"/>
    {Array.from({length:columns}, (_,i) => <g key={i}>
      {[0, height].map(y => <g key={y} transform={`translate(${width*i/columns},${y})`}>
        <path d={y===0?"M0 0v-10":"M0 0v10"} stroke="#716a55"/>
        <text x={width/columns/2} y={y===0?-3:11}>{String.fromCharCode(65+i)}</text>
      </g>)}
    </g>)}
    {Array.from({length:rows}, (_,i) => <g key={i}>
      {[-11,width+11].map(x => <text key={x} x={x} y={height*(i+.5)/rows}>{i+1}</text>)}
    </g>)}
    <rect width={width} height={height} fill="#eee8d6" stroke="#534d40" strokeWidth="3"/>
    <text x="0" y="1401" textAnchor="start">POLITICAL ATLAS  /  EUROPEAN THEATRE</text>
    <text x={width} y="1401" textAnchor="end">STANDARD MAP  ·  PLATE I</text>
  </g>;
}

export function SurfaceEngraving({uid,landIds,date}:{uid:string;landIds:string[];date?:string}) {
  const land = uid+"land", water = uid+"sea";
  return <g pointerEvents="none" aria-hidden="true">
    <defs>
      <clipPath id={land}>{landIds.map(id=><use key={id} href={"#"+uid+id}/>)}</clipPath>
      <mask id={water}><rect width={width} height={height} fill="white"/>
        <path d={`M0 0H${width}V${height}H0Z`} fill="black" clipPath={`url(#${land})`}/></mask>
      <clipPath id={uid+"page"}><rect width={width} height={height}/></clipPath>
    </defs>
    <g clipPath={`url(#${uid}page)`}>
      <g fill="none" stroke="#66756a" strokeWidth="1" opacity=".19">
        {Array.from({length:13},(_,i)=>{const x=(i-2)*178;
          return <path key={i} d={`M${620+(x-620)*.48} -60 Q${(620+x)/2} 570 ${x+(x-620)*.18} 1410`}/>;})}
        {Array.from({length:10},(_,i)=>{const y=(i-1)*175;
          return <path key={i} d={`M-30 ${y-55}Q700 ${y+150} 1560 ${y-85}`}/>;})}
      </g>
      <g mask={`url(#${water})`} fill="none" strokeLinejoin="round" opacity=".42">
        {[11,7,3].map((weight,i)=><g key={weight} strokeWidth={weight} stroke={i%2?"#cad8cb":"#647a73"}>
          {landIds.map(id=><use key={id} href={"#"+uid+id} className="shoreline"/>)}
        </g>)}
      </g>
      <g clipPath={`url(#${land})`} fill="none">
        <path d={rivers} stroke="#698b87" strokeWidth="1.7" opacity=".77"/>
        <path d={relief} stroke="#554937" strokeWidth="1.45" opacity=".71"/>
      </g>
    </g>
    <g transform="translate(175 260) scale(1.24)" fill="#45473a" textAnchor="middle" className="plate-title">
      <path d="M-99 -36h72m54 0h72M-24 -36l24 -5 24 5-24 5z" stroke="#5b604f" fill="none"/>
      <text y="8" fontSize="48">EUROPE</text>
      <text y="34" fontSize="17" fontStyle="italic">The Diplomatic Powers</text>
      {date && <text y="58" fontSize="18">{date}</text>}
      <path transform={date?"translate(0 24)":undefined} d="M-62 48h124m-87 4h50" stroke="#5b604f" fill="none"/>
    </g>
  </g>;
}
