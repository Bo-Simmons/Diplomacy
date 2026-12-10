type Box = {x:number; y:number; width:number; height:number};
type Site = {x:number; y:number};

// Each cell must be entirely painted. A summed-area table makes containment
// checks cheap enough to try several sizes and orientations on a crowded board.
function provinceMask(path:SVGPathElement) {
  const bounds=path.getBBox();
  const cell=Math.min(bounds.width,bounds.height)<120 ? .5 : 1.5;
  const left=Math.floor(bounds.x)-cell, top=Math.floor(bounds.y)-cell;
  const canvas=document.createElement("canvas");
  canvas.width=Math.ceil(bounds.width/cell)+3;
  canvas.height=Math.ceil(bounds.height/cell)+3;
  const ctx=canvas.getContext("2d")!;
  ctx.setTransform(1/cell,0,0,1/cell,-left/cell,-top/cell);
  ctx.fill(new Path2D(path.getAttribute("d")!),"evenodd");
  const {width,height}=canvas, pixels=ctx.getImageData(0,0,width,height).data;
  const stride=width+1, sum=new Uint32Array(stride*(height+1)), sites:Site[]=[];
  for(let y=0;y<height;y++) {
    let row=0;
    for(let x=0;x<width;x++) {
      const inside=pixels[(y*width+x)*4+3]===255;
      if(!inside)row++;
      else if(x%3===0 && y%3===0) sites.push({x:left+(x+.5)*cell,y:top+(y+.5)*cell});
      sum[(y+1)*stride+x+1]=row+sum[y*stride+x+1];
    }
  }
  function contains(b:Box) {
    const x=Math.floor((b.x-left)/cell), y=Math.floor((b.y-top)/cell);
    const r=Math.ceil((b.x+b.width-left)/cell), d=Math.ceil((b.y+b.height-top)/cell);
    return x>=0 && y>=0 && r<=width && d<=height &&
      sum[d*stride+r]-sum[y*stride+r]-sum[d*stride+x]+sum[y*stride+x]===0;
  }
  return {sites,contains};
}
const masks=new WeakMap<SVGPathElement,ReturnType<typeof provinceMask>>();
const angles=[0,-20,20,-40,40,-65,65].map(degrees=>{
  const radians=degrees*Math.PI/180;
  return {degrees,c:Math.cos(radians),s:Math.sin(radians)};
});

export function placeLabels(svg:SVGSVGElement) {
  const m=svg.getScreenCTM();
  if(!m)return;
  const obstacles=Array.from(svg.querySelectorAll("[data-unit-ink],[data-center],.coast-slot"), node=>{
    const r=node.getBoundingClientRect();
    return {fleet:node.getAttribute("data-unit-ink")==="fleet",x:(r.left-m.e)/m.a-2,y:(r.top-m.f)/m.d-2,width:r.width/m.a+4,height:r.height/m.d+4};
  });
  for(const text of svg.querySelectorAll<SVGTextElement>("text[data-label]")) {
    const path=document.getElementById(text.dataset.label!) as unknown as SVGPathElement;
    const mask=masks.get(path) ?? provinceMask(path);
    masks.set(path,mask);
    const sea=text.classList.contains("atlas-sea-name");
    const clear=(b:Box)=>mask.contains(b) && !obstacles.some(o=>!(sea && o.fleet) && b.x<o.x+o.width &&
      b.x+b.width>o.x && b.y<o.y+o.height && b.y+b.height>o.y);
    const curve=svg.querySelector<SVGTextElement>(`[data-curve="${text.dataset.label}"]`);
    text.style.visibility="hidden";
    if(curve) {
      curve.style.visibility="visible";
      curve.removeAttribute("transform");
      curveFit: for(const size of [21.6,19,17,15,13]) {
        curve.style.fontSize=size+"px";
        const glyphs=Array.from({length:curve.getNumberOfChars()},(_,i)=>curve.getExtentOfChar(i));
        for(let distance=0;distance<=72;distance+=2) for(let direction=0;direction<24;direction++) {
          const dx=Math.round(distance*Math.cos(direction*Math.PI/12)),dy=Math.round(distance*Math.sin(direction*Math.PI/12));
          if(glyphs.every(g=>clear({x:g.x+dx,y:g.y+dy,width:g.width,height:g.height}))) {
            curve.setAttribute("transform",`translate(${dx} ${dy})`); break curveFit;
          }
        }
        if(size===13)curve.style.visibility="hidden";
      }
      if(curve.style.visibility==="visible")continue;
    }
    const bounds=path.getBBox();
    const preferred=sea || !mask.sites.length ? {x:bounds.x+bounds.width/2,y:bounds.y+bounds.height/2} :
      mask.sites.reduce((sum,p)=>({x:sum.x+p.x/mask.sites.length,y:sum.y+p.y/mask.sites.length}),{x:0,y:0});
    const sites=[preferred,...mask.sites].sort((a,b)=>
      Math.hypot(a.x-preferred.x,a.y-preferred.y)-Math.hypot(b.x-preferred.x,b.y-preferred.y));
    // Test a rotated run as short strips, not its enclosing horizontal box:
    // a diagonal label can then fit along a narrow coast without crossing it.
    const full=text.dataset.name!, neverShorten=full==="Constantinople";
    const cap=25.92; // 120% of the reference Ruhr lettering (21.6 plate units).
    for(const name of neverShorten?[full]:[full,text.dataset.code!]) {
      text.textContent=name;
      let bestCost=Infinity, bestTransform="", bestSize=0;
      const sizes=name!==full?[16,14,12,10,8]:sea?[21.6,18,15,13]:[cap,24,22,20,18,16,14,12,...(neverShorten?[10,8]:[])];
      for(const size of sizes) {
        const sizeCost=sea?0:(cap-size)*2.5;
        if(sizeCost>=bestCost)break;
        text.style.fontSize=size+"px";
        const b=text.getBBox(), count=Math.ceil(b.width/8), w=b.width/count,h=b.height;
        for(const {degrees,c,s} of angles) for(const {x:cx,y:cy} of sites) {
          const cost=sizeCost+Math.hypot(cx-preferred.x,cy-preferred.y)+Math.abs(degrees)*.12;
          if(cost>=bestCost)break;
          let fits=true;
          for(let i=0;i<count && fits;i++) {
            const offset=(i+.5)*w-b.width/2;
            const width=w*c+h*Math.abs(s),height=w*Math.abs(s)+h*c;
            fits=clear({x:cx+c*offset-width/2,y:cy+s*offset-height/2,width,height});
          }
          if(!fits)continue;
          bestTransform=`translate(${cx} ${cy}) rotate(${degrees}) translate(${-b.x-b.width/2} ${-b.y-h/2})`;
          bestCost=cost; bestSize=size;
          break;
        }
        if(sea && bestTransform)break;
      }
      if(bestTransform){
        text.style.fontSize=bestSize+"px";
        text.setAttribute("transform",bestTransform);
        text.style.visibility="visible";
        break;
      }
    }
  }
}
