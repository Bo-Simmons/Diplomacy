import { useId, useLayoutEffect, useRef, useState } from "react";
import { placeLabels } from "./placeLabels";
import geometry from "./standard.json";
import authored from "./standard-layout.json";
import { standardCities } from "./standardCities";
import { standardCoasts } from "./standardCoasts";
import { schematicLocation, schematicPath, schematicTiles } from "./standardSchematic";
import { coastalFleetSites } from "./coastalFleetSites";
import { PlateFrame, SurfaceEngraving } from "./Engraving";
import { AtlasNotation } from "./AtlasNotation";
import { UnitSilhouette } from "./UnitSilhouette";
import "./atlas.css";

export type BoardUnit = { id:number; location:string; type:string; power:string; dislodged:boolean };
export type PublicBoard = {units:BoardUnit[]; centers:Record<string,string>; territory:Record<string,string>};
type Region = {id:string; name:string; code:string; path:string; anchor:readonly number[]; locations:Record<string, number[]>; opening:string};
type OrderLine = {source:string; action:string; subject?:string; target?:string; outcome?:string};
type Pick = {label:string; source:string; locations:string[]; choose:(id:string)=>void; cancel:()=>void; adjustment?:"build"|"disband"};
const regions = geometry as unknown as Region[];
const classicRegions = regions;
const schematicRegions = classicRegions.map(region=>{
  const anchor=schematicTiles.get(region.code);
  if(!anchor)throw Error("Missing schematic tile: "+region.code);
  const [x,y]=anchor;
  const coastCount=Object.keys(region.locations).filter(id=>/_c\d+$/.test(id)).length;
  const locations=Object.fromEntries(Object.keys(region.locations).map(id=>[id,schematicLocation(id,coastCount,x,y)]));
  return {...region,anchor,path:schematicPath(x,y),locations};
});
const schematicAnchors=new Map(schematicRegions.flatMap(region=>Object.entries(region.locations)));
const landIds = regions.filter(region => region.id.startsWith("l_")).map(region => region.id);
const placements:Record<string,{x:number;y:number;size:number;angle:number;bend:number|null}>=authored.items;
const baseAnchors = new Map(regions.flatMap(r=>Object.entries(r.locations)));
for (const [slot,site] of Object.entries(coastalFleetSites)) baseAnchors.set(slot,site);
const authoredAnchors=new Map(baseAnchors);
for(const slot of baseAnchors.keys()){
  const p=placements["Unit:"+slot];
  if(p)authoredAnchors.set(slot,[p.x,p.y+(coastalFleetSites[slot]?4:0)]);
}
const waterways:Record<string,string> = {
  SKA:"M581 553 Q628 544 650 523 T674 486",
  BOT:"M816 365 Q802 418 841 448 T933 446",
  ENG:"M295 770 Q365 792 449 745",
  IRI:"M205 733 Q268 712 333 685",
  BAL:"M770 643 Q829 620 869 568",
};
const coastTagSites:Record<string,number[]> = {l_spain_c1:[210,964], l_spain_c2:[210,1206]};
const provinceOf = (location:string) => location.replace(/_(?:l|s|c\d+)$/, "");
// Strong ink for pieces and centers; lighter wash for the same power's territory.
const palette: Record<string, { ink: string; wash: string }> = {
  austria:  { ink: "#91620d", wash: "#dcba62" },
  england:  { ink: "#a52c36", wash: "#d88280" },
  france:   { ink: "#285695", wash: "#86aadd" },
  germany:  { ink: "#37393b", wash: "#858789" },
  italy:    { ink: "#386b37", wash: "#99bd83" },
  russia:   { ink: "#704783", wash: "#b99dc8" },
  turkey:   { ink: "#14756f", wash: "#74beb2" },
};
const title = (s:string) => s.charAt(0).toUpperCase()+s.slice(1);
// Dense coastlines need separate label anchors; moving type must never move a unit.
const labelOffsets: Record<string, [number, number]> = {
  APU: [-7, 18], ADR: [21, -27], BEL: [-2, -42], RUH: [7, -5],
  DEN: [9,-12.75],
  CLY: [-14, -5], EDI: [7, -24], ENG: [-54, -20],
  HEL: [-12, -10], PIE: [-6, -26], WAL: [12, -9],
};
const coastName = (id:string, region:Region) => {
  if (id.endsWith("_s")) return "Sea";
  if (!/_(c1|c2)$/.test(id) || Object.keys(region.locations).length<3) return id.endsWith("_l") ? "Land" : "Coast";
  if (id.endsWith("_c2")) return "South Coast";
  return region.id==="l_bulgaria" ? "East Coast" : "North Coast";
};

export function locationName(location:string) {
  const region=regions.find(r=>r.id===provinceOf(location));
  if (!region) return location;
  if (location.endsWith("_l") && Object.keys(region.locations).length>1) return region.name+" (Land)";
  if (/_c\d+$/.test(location)) return region.name+" ("+coastName(location,region)+")";
  return region.name;
}

export function SlotProof({editorSeed=false}:{editorSeed?:boolean}={}) {
  const units=regions.flatMap(r=>Object.keys(r.locations).map(location=>({
    location,type:location.endsWith("_l")?"army":"fleet",power:r.opening,dislodged:false
  }))).map((u,id)=>({...u,id}));
  return <main className="workspace"><Atlas editorSeed={editorSeed} caption={`Slot study · all ${units.length} locations`} board={{units,territory:{},centers:Object.fromEntries(Object.keys(standardCities).map(id=>[id,""]))}}/></main>;
}

export function Atlas({ board, caption, phase, orders=[], pick, controls, unitMenu, editorSeed=false }: {board:PublicBoard;caption:string;phase?:{kind:string;year:number};orders?:OrderLine[];pick?:Pick;controls?:React.ReactNode;unitMenu?:React.ReactNode;editorSeed?:boolean}) {
  const [theme,setTheme]=useState(()=>localStorage.getItem("diplomacy.standard.theme")==="simplified"?"simplified":"classic");
  const simplified=!editorSeed && theme==="simplified";
  const regions=simplified?schematicRegions:classicRegions;
  const anchors=simplified?schematicAnchors:editorSeed?baseAnchors:authoredAnchors;
  const uid=useId().replaceAll(":","");
  const plate=useRef<SVGSVGElement>(null);
  useLayoutEffect(()=>{
    if(!plate.current)return;
    placeLabels(plate.current);
    // An unreshaped editor label is positioned by its ink bounds, including curved type.
    for(const text of plate.current.querySelectorAll<SVGTextElement>("[data-center-type]")){
      const box=text.getBBox();
      text.setAttribute("transform",`translate(${-box.x-box.width/2} ${-box.y-box.height/2})`);
    }
  },[board,simplified]);
  const [selected,setSelected]=useState("");
  const [zoom,setZoom]=useState(1);
  const selectedRegion=regions.find(r=>r.id===selected);
  const allowed=new Set(pick?.locations);
  const [buildSite,setBuildSite]=useState("");
  const site=pick?.adjustment==="build"?regions.find(r=>r.id===buildSite):undefined;
  const buildOptions=site?Object.keys(site.locations).filter(id=>allowed.has(id)):[];
  const menu=site && buildOptions.length ? <div className="unit-menu" role="group" aria-label={"Orders for "+site.name}>
    <strong>{site.name}</strong>
    {buildOptions.map(id=>{
      const label=id.endsWith("_l")?"Build army":buildOptions.length>2?"Build fleet: "+coastName(id,site):"Build fleet";
      return <button key={id} onClick={()=>{pick?.choose(id);setBuildSite("");}}>{label}</button>;
    })}
  </div>:unitMenu;
  const menuAnchor=site?.anchor ?? anchors.get(pick?.source ?? "");
  // Prefer the side with the fewest legal targets under the menu so a direct
  // move remains a two-click action even before the operator chooses a verb.
  const menuPosition=menu && menuAnchor ? [[34,-25],[-234,-25],[-100,32],[-100,-216]]
    .map(([dx,dy])=>[Math.max(0,Math.min(1324,menuAnchor[0]+dx)),Math.max(0,Math.min(1165,menuAnchor[1]+dy))])
    .map(([x,y])=>({x,y,covered:[...allowed].filter(id=>{
      const p=anchors.get(id); return p && p[0]>=x && p[0]<=x+200 && p[1]>=y && p[1]<=y+192;
    }).length})).sort((a,b)=>a.covered-b.covered)[0] : undefined;
  const provinceTargets=new Set(pick?.locations.map(provinceOf));
  const selectedUnits=board.units.filter(u=>provinceOf(u.location)===selected);
  // The quadratic move curve's midpoint sits 4 units right and 6 above its chord.
  const midpoint=(a:number[],b:number[])=>[(a[0]+b[0])/2+4,(a[1]+b[1])/2-6];
  const supportedRoutes=new Map<string,{point:number[];count:number}>();
  for(const move of orders){
    if(!move.action.startsWith("move") || !move.target) continue;
    const targetProvince=provinceOf(move.target);
    const count=orders.filter(s=>s.action==="support_move" && s.subject===move.source && s.target && provinceOf(s.target)===targetProvince).length;
    const a=anchors.get(move.source), b=anchors.get(move.target);
    if(count && a && b) supportedRoutes.set(move.source+":"+targetProvince,{point:midpoint(a,b),count});
  }
  function select(region:Region) {
    setSelected(region.id);
    if(pick?.adjustment==="build"){setBuildSite(region.id);return;}
    const matches=Object.keys(region.locations).filter(id=>allowed.has(id));
    if(matches.length===1) pick?.choose(matches[0]);
  }
  function affiliation(r:Region) {return board.territory[r.id] || r.opening;}
  return <section className="atlas" aria-label={caption}>
    <div className="atlas-heading"><div><span>{simplified?"STANDARD DIPLOMACY":"POLITICAL ATLAS · PLATE I"}</span><h2>The European theatre</h2></div>
      <div className="atlas-tools"><span>{caption}</span>
        {!editorSeed && <select aria-label="Map theme" value={theme} onChange={event=>{
          setTheme(event.target.value);
          localStorage.setItem("diplomacy.standard.theme",event.target.value);
        }}><option value="classic">Classic</option><option value="simplified">Simplified</option></select>}
        {pick && <span>{pick.adjustment==="build"?"Select a build site":pick.adjustment==="disband"?"Select a unit to disband":!pick.source ? "Select unit or build site" : regions.find(r=>r.id===provinceOf(pick.source))?.name+" · "+pick.label}</span>}
        {(pick?.source || buildOptions.length>0) && <button title="Cancel selection" aria-label="Cancel selection" onClick={()=>{setBuildSite("");pick?.cancel();}}>&times;</button>}
        <button title="Zoom out" aria-label="Zoom out" disabled={zoom===1} onClick={()=>setZoom(zoom-1)}>&minus;</button>
        <button title="Zoom in" aria-label="Zoom in" disabled={zoom===3} onClick={()=>setZoom(zoom+1)}>+</button>
      </div></div>
    {controls}
    <div className="atlas-layout"><div className="atlas-scroll" data-zoom={zoom} tabIndex={0} aria-label="Scrollable map">
      <svg ref={plate} role="group" aria-label="Standard Diplomacy map" className={simplified?"schematic-map":undefined} viewBox="-44 -36 1612 1450" style={{width:(100*zoom)+"%"}}>
        <defs>
          {(["land","sea"] as const).map(surface=>
            <filter key={surface} id={uid+surface+"-halo"} x="-30%" y="-80%" width="160%" height="260%" colorInterpolationFilters="sRGB">
              <feMorphology in="SourceAlpha" operator="dilate" radius="1.4"/>
              <feGaussianBlur stdDeviation="1.1" result="feather"/>
              <feFlood floodColor={surface==="land"?"#eee5cc":"#ced8c9"}/>
              <feComposite in2="feather" operator="in"/>
              <feMerge><feMergeNode/><feMergeNode in="SourceGraphic"/></feMerge>
            </filter>)}
          {Object.entries(waterways).map(([code,d])=><path key={code} id={uid+code+"-type"} d={d}/>)}
          {regions.map(region=><path key={region.id} id={uid+region.id} d={region.path} fillRule="evenodd"/>)}
          {Object.entries(palette).map(([power,{wash}])=><linearGradient key={power} id={uid+power} x1="0" y1="0" x2=".9" y2=".8">
            <stop stopColor={wash}/><stop offset=".55" stopColor={wash} stopOpacity=".57"/><stop offset="1" stopColor={wash} stopOpacity=".82"/>
          </linearGradient>)}
          <filter id={uid+"grain"} x="0" y="0" width="100%" height="100%">
            <feTurbulence type="fractalNoise" baseFrequency=".38" numOctaves="2" stitchTiles="stitch"/>
            <feColorMatrix type="saturate" values="0"/>
          </filter>
          <marker id={uid+"arrow"} viewBox="0 0 10 10" refX="8" refY="5" markerWidth="4" markerHeight="4" orient="auto"><path d="M0 0L10 5L0 10Z" fill="#263f41"/></marker>
        </defs>
        {!simplified && <PlateFrame/>}
        {simplified && <text x="5" y="20" className="schematic-title">{phase?`${title(phase.kind.split("_")[0])} ${phase.year}`:"Standard board"}</text>}
        {regions.map(r=><use key={r.id} data-province={r.id} href={"#"+uid+r.id}
          fill={r.id.startsWith("s_")?(simplified?"#d6e8ec":"#ced8c9"):affiliation(r)?(simplified?palette[affiliation(r)]?.wash:`url(#${uid+affiliation(r)})`):"#eee5cc"}
          className={"atlas-region"+(r.id.startsWith("s_")?" sea-zone":"")}
          onClick={()=>select(r)}><title>{r.name}</title></use>)}
        {!simplified && <SurfaceEngraving uid={uid} landIds={landIds} date={phase && `${title(phase.kind.split("_")[0])} ${phase.year}`}/>}
        <g pointerEvents="none">
          {!simplified && <rect width="1524" height="1357" filter={`url(#${uid}grain)`} opacity=".12" style={{mixBlendMode:"multiply"}}/>}
          {regions.filter(r=>r.id===selected||provinceTargets.has(r.id)).map(r=>
            <use key={r.id} href={"#"+uid+r.id} fill={provinceTargets.has(r.id)?"#167951":"none"} fillOpacity=".19" className={provinceTargets.has(r.id)?"available-border":"selected-border"}/>)}
          {regions.map(r=>{
            const [x,y]=r.anchor, sea=r.id.startsWith("s_");
            if(simplified)return <g key={r.id}>
              <text className="schematic-code" x={x} y={y-24} textAnchor="middle">{r.code}</text>
              {Object.entries(r.locations).map(([id,[slotX,slotY]])=><path key={id} data-schematic-slot={id}
                className="schematic-slot" d={`M${slotX-18} ${slotY+10}h36`}/>)}
            </g>;
            const [dx,dy]=labelOffsets[r.code] ?? [0,-17];
            const label=sea?r.name.replace(" Ocean","").replace("Mediterranean","Med."):r.name;
            const halo=`url(#${uid}${sea?"sea":"land"}-halo)`;
            const p=!editorSeed && placements["Label:"+r.id];
            if(p){
              const span=Math.max(40,label.length*p.size*.53), pathId=uid+r.code+"-edited";
              const curve=p.bend!==null?pathId:waterways[r.code]?uid+r.code+"-type":null;
              return <g key={r.id} transform={`translate(${p.x} ${p.y}) rotate(${p.angle})`}>
                {p.bend!==null && <defs><path id={pathId} d={`M${-span} ${p.bend} Q0 ${-p.bend} ${span} ${p.bend}`}/></defs>}
                <text filter={halo} className={sea?"atlas-sea-name":"atlas-place-name"} style={{fontSize:p.size}} textAnchor="middle" data-center-type={p.bend===null?true:undefined}>
                  {curve?<textPath href={"#"+curve} startOffset="50%">{label}</textPath>:label}
                </text>
              </g>;
            }
            return <g key={r.id}>
              {waterways[r.code] && <text filter={halo} data-curve={uid+r.id} className="atlas-sea-name" textAnchor="middle">
                <textPath href={"#"+uid+r.code+"-type"} startOffset="50%">{label}</textPath>
              </text>}
              <text filter={halo} data-label={uid+r.id} data-name={label} data-code={r.code==="DEN"?"DK":r.code} className={sea?"atlas-sea-name":"atlas-place-name"} x={x+dx} y={Math.max(18,y+dy)} textAnchor="middle">{label}</text>
            </g>;})}
          {orders.map(o=>{
            const a=anchors.get(o.source), subject=anchors.get(o.subject ?? "");
            if(!a)return null;
            if(o.action==="hold")return <ellipse key={o.source} cx={a[0]} cy={a[1]} rx="34" ry="22" fill="none" stroke="#50483b" strokeWidth="3"/>;
            const support=o.action.startsWith("support_"), convoy=o.action==="convoy";
            let end=anchors.get(o.target || o.subject || "");
            if(!end)return null;
            if(subject && o.target && (support || convoy)){
              // Join the supported route, including its actual coast when the move is visible.
              end=supportedRoutes.get(o.subject+":"+provinceOf(o.target))?.point ?? midpoint(subject,end);
            }
            const color=support?"#724523":convoy?"#18567b":"#263f41";
            return <g key={o.source} data-order={o.action} fill="none" stroke={color} strokeWidth="4">
              <path d={`M${a} Q${(a[0]+end[0])/2+8} ${(a[1]+end[1])/2-12} ${end}`}
                strokeDasharray={support?"10 6":convoy || o.action==="move_via_convoy"?"3 5":o.action==="retreat"?"15 5 3 5":undefined}
                markerEnd={support || convoy?undefined:`url(#${uid}arrow)`}/>
              {(support || convoy) && <circle cx={end[0]} cy={end[1]} r="5" fill="#f5efdd"/>}
              {o.outcome && o.outcome!=="succeeded" && <path d={`M${end[0]-6} ${end[1]-6}l12 12m0 -12l-12 12`} stroke="#972e27"/>}
            </g>;
          })}
          {[...supportedRoutes].map(([key,{point:[x,y],count}])=><g key={key} transform={`translate(${x} ${y})`} data-support-count={count}>
            <title>{count} support {count===1?"order":"orders"} for this move</title>
            <rect x="-13" y="-10" width="26" height="20" rx="2" fill="#fff5dd" stroke="#724523" strokeWidth="2"/>
            <text y="6" textAnchor="middle" fontSize="17" fill="#56351e">+{count}</text>
          </g>)}
          {Object.entries(board.centers).map(([province, controller])=>{
            const [city, x, y] = standardCities[province];
            const tile=simplified?schematicRegions.find(r=>r.id===province)?.anchor:undefined;
            const p=tile?{x:tile[0]+38,y:tile[1]-35}:editorSeed?undefined:placements["Center:"+province];
            return <circle key={province} data-center={province} aria-label={city+" supply center"}
              cx={p?.x??x} cy={p?.y??y} r="5.8" stroke="#3f4034" strokeWidth="2" fill={palette[controller]?.ink ?? "#fcf5df"}/>;
          })}
        </g>
        {!simplified && Object.entries(standardCoasts).filter(([id])=>allowed.has(id)).map(([id,path])=>{
          const region=regions.find(r=>r.id===provinceOf(id))!;
          const name=region.name+": "+coastName(id,region);
          return <g key={id} className="shore-choice" onClick={()=>{if(pick?.adjustment==="build")select(region);else {setSelected(region.id);pick?.choose(id);}}}>
            <title>{name}</title>
            <path d={path} className="shore-ink"/>
            <path d={path} className="shore-hit" data-coast={id} aria-label={name}/>
          </g>;
        })}
        {regions.filter(r=>Object.keys(r.locations).length>2).flatMap(r=>
          Object.entries(r.locations).filter(([id])=>/_c\d+$/.test(id)).map(([id,[x,y]])=>{
            const active=allowed.has(id), name=coastName(id,r);
            const tag=editorSeed||simplified?undefined:placements["Coast:"+id];
            const [tagX,tagY]=simplified?[x,y-16]:tag?[tag.x,tag.y]:coastTagSites[id] ?? [x,y+16];
            return <g key={id} data-tag={id} transform={`translate(${tagX} ${tagY})`} className={"coast-slot"+(active?" legal":"")}
              pointerEvents={active?"all":"none"} onClick={()=>{if(active){if(pick?.adjustment==="build")select(r);else {setSelected(r.id);pick?.choose(id);}}}}>
              <title>{r.name+": "+name}</title>
              <rect x="-13" y="-8" width="26" height="16" rx="3"/>
              <text textAnchor="middle" y="5">{name[0]}C</text>
            </g>;
          }))}
        <g pointerEvents="none" aria-label="Units">
          {board.units.map(u=>{
            const a=anchors.get(u.location);if(!a)return null;
            const [width,height]=simplified?[40,26]:[68,48];
            return <svg key={u.id} data-slot={u.location} x={a[0]-width/2+(u.dislodged?(simplified?28:36):0)} y={a[1]-height/2+(u.dislodged?(simplified?4:28):0)-(!simplified&&coastalFleetSites[u.location]?4:0)}
              width={width} height={height} viewBox="-3 -3 106 72" opacity={u.dislodged ? 0.65 : 1}
              pointerEvents={pick && allowed.has(u.location)?"all":"none"}
              onClick={()=>{setSelected(provinceOf(u.location));pick?.choose(u.location);}}>
              <rect x="-3" y="-3" width="106" height="72" fill="transparent"/>
              <g data-unit-ink={u.type}><UnitSilhouette fleet={u.type==="fleet"} ink={palette[u.power]?.ink ?? "#414b48"}/></g>
            </svg>;})}
        </g>
        {pick?.adjustment && orders.map(order=>{
          const point=anchors.get(order.source);
          if (!point) return null;
          const disband=order.action==="disband";
          return <g key={order.source} transform={`translate(${point[0]} ${point[1]})`}
            className="adjustment-mark" onClick={()=>pick.choose(order.source)}>
            <title>{disband?"Undo disband":"Undo build"}</title>
            <rect x="-27" y="-17" width="54" height="34" rx="3" fill={disband?"#fff2":"#f7efde"} stroke={disband?"#922d29":"#27624c"} strokeDasharray="4 2"/>
            {disband ? <path d="M-20 13L20 -13" stroke="#922d29" strokeWidth="5"/> :
              <svg x="-24" y="-16" width="48" height="32" viewBox="-3 -3 106 72"><UnitSilhouette fleet={order.action==="build_fleet"} ink="#27624c"/></svg>}
          </g>;
        })}
        {menuPosition && <foreignObject x={menuPosition.x} y={menuPosition.y} width="200" height="192" pointerEvents="none">
          {menu}
        </foreignObject>}
      </svg>
    </div><aside className="atlas-margin">
      <h3>Province register</h3>
      <select aria-label="Inspect province" value={selected} onChange={e=>setSelected(e.target.value)}>
        <option value="">Select province</option>{regions.map(r=><option key={r.id} value={r.id}>{r.name}</option>)}
      </select>
      {selectedRegion && <div className="atlas-record">
        <h4>{selectedRegion.name}</h4>
        <dl><dt>Affiliation</dt><dd>{selected.startsWith("s_")?"Open sea":title(affiliation(selectedRegion)||"neutral")}</dd>
        <dt>Supply center</dt><dd>{selected in board.centers?standardCities[selected][0]+": "+title(board.centers[selected]||"neutral"):"None"}</dd>
        <dt>Units</dt><dd>{selectedUnits.length===0?"Vacant":selectedUnits.map(u=>title(u.power)+" "+u.type+(u.dislodged?" (dislodged)":"")).join(", ")}</dd></dl>
        {pick && !pick.adjustment && Object.keys(selectedRegion.locations).filter(id=>allowed.has(id)).map(id=><button key={id} onClick={()=>pick.choose(id)}>{pick.label}: {coastName(id,selectedRegion)}</button>)}
      </div>}
      <h3>Territorial colors</h3><ul className="atlas-key">{Object.entries(palette).map(([power,{wash}])=><li key={power}><i style={{background:wash}}/>{title(power)}</li>)}</ul>
      <h3>Map key</h3><div className="atlas-symbols">
        {["Army", "Fleet"].map(label=><div className="atlas-unit-key" key={label}>
          <svg width="38" height="26" viewBox="-3 -3 106 72" aria-hidden="true">
            <UnitSilhouette fleet={label==="Fleet"} ink="#464236"/>
          </svg>{label}
        </div>)}
      </div>
      <AtlasNotation/>
    </aside></div>
  </section>;
}
