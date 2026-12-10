import { useLayoutEffect, useRef, useState } from "react";
import { SlotProof } from "./Atlas";
import authored from "./standard-layout.json";
import "./editor.css";

type Kind = "Label" | "Unit" | "Coast" | "Center";
type Position = { x:number; y:number; size:number; angle:number; bend:number|null };
type Layout = Record<string,Position>;
type Item = { id:string; name:string; kind:Kind; group:SVGGElement; original:SVGGraphicsElement; base:Position };
const ns="http://www.w3.org/2000/svg", storage="diplomacy.standard.map-editor.v1";
const kinds:Kind[]=["Label","Unit","Coast","Center"];
const round=(n:number)=>Math.round(n*10)/10;

function readLayout(raw:string):Layout {
  const doc=JSON.parse(raw);
  if(doc.version!==1 || doc.map!=="standard" || !doc.items || typeof doc.items!=="object") throw Error("Not a standard map layout.");
  const result:Layout={};
  for(const [key,value] of Object.entries(doc.items)){
    const p=value as Position;
    if(!/^(Label|Unit|Coast|Center):[ls]_[a-z0-9_]+$/.test(key) || !p ||
      ![p.x,p.y,p.size,p.angle].every(Number.isFinite) || p.size<=0 || (p.bend!==null&&!Number.isFinite(p.bend))) throw Error("Invalid placement: "+key);
    result[key]=p;
  }
  return result;
}
const serialize=(items:Layout)=>JSON.stringify({version:1,map:"standard",items},null,2);

// Preserve the proof's fitted lettering until explicitly reshaped. Translation,
// rotation and sizing alone retain the original engraved baseline.
function paint(item:Item,p:Position) {
  const {group,original,base}=item;
  group.querySelector("[data-custom]")?.remove();
  original.style.display="";
  if(item.kind==="Label" && p.bend!==null){
    original.style.display="none";
    const custom=document.createElementNS(ns,"g"), path=document.createElementNS(ns,"path");
    const text=document.createElementNS(ns,"text"), run=document.createElementNS(ns,"textPath");
    custom.dataset.custom=""; path.id="edit-curve-"+item.id.slice(6);
    const span=Math.max(40,item.name.length*p.size*.53);
    path.setAttribute("d",`M${-span} ${p.bend} Q0 ${-p.bend} ${span} ${p.bend}`);path.setAttribute("fill","none");
    text.setAttribute("class",original.getAttribute("class")??"");text.style.fontSize=p.size+"px";
    text.setAttribute("filter",original.getAttribute("filter")??"none");
    text.setAttribute("text-anchor","middle");run.setAttribute("href","#"+path.id);run.setAttribute("startOffset","50%");run.textContent=item.name;
    text.append(run);custom.append(path,text);group.append(custom);
    group.setAttribute("transform",`translate(${p.x} ${p.y}) rotate(${p.angle})`);
  } else {
    group.setAttribute("transform",`translate(${p.x} ${p.y}) rotate(${p.angle-base.angle}) scale(${p.size/base.size}) translate(${-base.x} ${-base.y})`);
  }
}

export function MapEditor(){
  const seed=useRef<HTMLDivElement>(null), canvas=useRef<HTMLDivElement>(null);
  const items=useRef(new Map<string,Item>()), history=useRef<Layout[]>([]);
  const drag=useRef<{id:string;start:DOMPoint;at:Position;before:Layout}|null>(null);
  const [ready,setReady]=useState(false),[layout,setLayout]=useState<Layout>(authored.items);
  const [selected,select]=useState(""),[kind,setKind]=useState<Kind>("Label"),[zoom,setZoom]=useState(1);
  const [status,message]=useState(""),[hidden,setHidden]=useState<Kind[]>([]);
  const file=useRef<HTMLInputElement>(null);

  useLayoutEffect(()=>{
    const source=seed.current?.querySelector<SVGSVGElement>(".atlas-scroll > svg");
    if(!source || !canvas.current)return;
    const svg=source.cloneNode(true) as SVGSVGElement;
    canvas.current.replaceChildren(svg);items.current.clear();
    // getBoundingClientRect includes nested viewport, fitted-text and tag transforms.
    const inv=svg.getScreenCTM()!.inverse();
    function register(node:SVGGraphicsElement,kind:Kind,key:string,name:string){
      node.style.visibility="visible";
      const r=node.getBoundingClientRect(), center=new DOMPoint(r.x+r.width/2,r.y+r.height/2).matrixTransform(inv);
      const id=kind+":"+key, group=document.createElementNS(ns,"g");
      node.before(group);group.append(node);group.dataset.edit=id;group.style.pointerEvents="all";
      node.setAttribute("pointer-events","all");
      const t=node.transform?.baseVal.consolidate()?.matrix;
      items.current.set(id,{id,name,kind,group,original:node,base:{x:round(center.x),y:round(center.y),
        size:kind==="Label"?parseFloat(getComputedStyle(node).fontSize):1,angle:t?round(Math.atan2(t.b,t.a)*180/Math.PI):0,bend:null}});
    }
    for(const flat of svg.querySelectorAll<SVGTextElement>("[data-label]")){
      const key=flat.dataset.label!, curve=svg.querySelector<SVGTextElement>(`[data-curve="${key}"]`);
      const node=curve?.style.visibility==="visible"?curve:flat;
      if(node!==flat)flat.remove();else curve?.remove();
      if(node.style.visibility==="hidden"){node.textContent=flat.dataset.name!;node.style.fontSize="16px";}
      register(node,"Label",key.slice(key.search(/[ls]_/)),flat.dataset.name!);
    }
    for(const [attr,k] of [["slot","Unit"],["tag","Coast"],["center","Center"]] as const){
      for(const node of svg.querySelectorAll<SVGGraphicsElement>(`[data-${attr}]`)){
        const id=node.dataset[attr]!;register(node,k,id,id.slice(2).replaceAll("_"," "));
      }
    }
    try {const saved=localStorage.getItem(storage);if(saved)setLayout(readLayout(saved));}
    catch {message("Saved layout could not be read.");}
    setReady(true);
  },[]);
  useLayoutEffect(()=>{
    for(const item of items.current.values()){
      paint(item,layout[item.id]??item.base);
      item.group.style.display=hidden.includes(item.kind)?"none":"";
      item.group.classList.toggle("edit-selected",selected===item.id);
    }
  },[ready,layout,selected,hidden]);
  function persist(next:Layout){
    setLayout(next);
    try{localStorage.setItem(storage,serialize(next));}catch{message("Browser storage unavailable. Export to keep your edits.");}
  }
  function change(next:Layout){history.current.push(layout);persist(next);}
  const item=items.current.get(selected), pos=item && (layout[selected]??item.base);
  function setValue(key:keyof Position,value:number|null){if(pos)change({...layout,[selected]:{...pos,[key]:value}});}
  function point(e:React.PointerEvent){return new DOMPoint(e.clientX,e.clientY).matrixTransform(canvas.current!.querySelector("svg")!.getScreenCTM()!.inverse());}

  return <main className="layout-editor">
    {!ready && <div ref={seed} className="editor-seed"><SlotProof editorSeed/></div>}
    <header><h1>Atlas layout editor</h1><a href="?slot-proof">Slot proof</a>
      <button disabled={!history.current.length} onClick={()=>persist(history.current.pop()!)}>Undo</button>
      <button onClick={()=>file.current?.click()}>Import layout</button>
      <input hidden ref={file} type="file" accept=".json" onChange={async e=>{const f=e.target.files?.[0];e.target.value="";if(f)try{const data=readLayout(await f.text());change(data);message("Layout imported.");}catch(err){message(String(err));}}}/>
      <button onClick={()=>{const url=URL.createObjectURL(new Blob([serialize(layout)],{type:"application/json"}));const a=document.createElement("a");a.href=url;a.download="standard-atlas-layout.json";a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);}}>Export layout</button>
    </header>
    <aside><label>Layer<select aria-label="Layer" value={kind} onChange={e=>{setKind(e.target.value as Kind);select("");}}>{kinds.map(k=><option key={k}>{k}</option>)}</select></label>
      <label>Selection<select aria-label="Selection" value={selected} onChange={e=>select(e.target.value)}><option value="">Select an item</option>{[...items.current.values()].filter(i=>i.kind===kind).map(i=><option key={i.id} value={i.id}>{i.name}</option>)}</select></label>
      <label>Zoom<select aria-label="Zoom" value={zoom} onChange={e=>setZoom(+e.target.value)}>{[1,1.5,2,3].map(z=><option key={z} value={z}>{z*100}%</option>)}</select></label>
      {item && pos && <fieldset><legend>{item.name}</legend>{(["x","y",...(kind==="Label"?["size","angle","bend"]:[])] as (keyof Position)[]).map(key=><label key={key}>{{x:"X",y:"Y",size:"Type size",angle:"Rotation",bend:"Curve"}[key]}
        <input type="number" step={1} value={pos[key]??""} placeholder="Original" onChange={e=>{const v=e.target.valueAsNumber;if(Number.isFinite(v)&&(key!=="size"||v>0))setValue(key,v);else if(key==="bend")setValue(key,null);}}/></label>)}
        <button disabled={!layout[selected]} onClick={()=>{const next={...layout};delete next[selected];change(next);}}>Reset item</button></fieldset>}
      <fieldset><legend>Visible layers</legend>{kinds.map(k=><label key={k}><input type="checkbox" checked={!hidden.includes(k)} onChange={()=>setHidden(hidden.includes(k)?hidden.filter(h=>h!==k):[...hidden,k])}/>{k}</label>)}</fieldset>
      <p role="status">{status}</p>
    </aside>
    <section className="editor-scroll"><div className="editor-plate" ref={canvas} style={{width:zoom*100+"%"}}
      onPointerDown={e=>{if(e.button!==0)return;const id=(e.target as Element).closest<SVGGElement>("[data-edit]")?.dataset.edit;const i=id&&items.current.get(id);if(!i)return;
        select(i.id);setKind(i.kind);drag.current={id:i.id,start:point(e),at:layout[i.id]??i.base,before:layout};e.currentTarget.setPointerCapture(e.pointerId);}}
      onPointerMove={e=>{const d=drag.current;if(!d)return;const p=point(e);setLayout({...d.before,[d.id]:{...d.at,x:round(d.at.x+p.x-d.start.x),y:round(d.at.y+p.y-d.start.y)}});}}
      onPointerUp={()=>{const d=drag.current;drag.current=null;if(d && layout!==d.before){history.current.push(d.before);persist({...layout});}}}
      onPointerCancel={()=>{if(drag.current)setLayout(drag.current.before);drag.current=null;}}/></section>
  </main>;
}
