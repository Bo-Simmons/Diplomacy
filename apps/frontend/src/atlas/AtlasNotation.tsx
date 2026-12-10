import type { ReactNode } from "react";

function Sample({name,children}:{name:string;children:ReactNode}){
  return <div className="notation-row"><svg aria-hidden="true" viewBox="0 0 58 24">{children}</svg><span>{name}</span></div>;
}

export function AtlasNotation(){
  return <div className="atlas-notation">
    {(["Neutral center","Controlled center"] as const).map((name,i)=><Sample key={name} name={name}>
      <circle cx="27" cy="12" r="5.8" stroke="#3f4034" strokeWidth="2" fill={i?"#566687":"#fcf5df"}/>
    </Sample>)}
    {["North","South","East"].map(dir=><Sample key={dir} name={dir+" coast"}>
      <rect x="15" y="4" width="25" height="16" rx="3" stroke="#817b65" fill="#f7efda"/>
      <text x="27" y="17" textAnchor="middle" fontSize="13">{dir[0]}C</text>
    </Sample>)}
    <h3>Order marks</h3>
    <Sample name="Hold"><ellipse cx="27" cy="12" rx="16" ry="8" fill="none" stroke="#50483b" strokeWidth="2"/></Sample>
    {[
      ["Move","","#263f41"],["Move via convoy","2 3","#263f41"],["Retreat","9 3 2 3","#263f41"],
      ["Support","6 4","#724523"],["Convoy","2 3","#18567b"]
    ].map(([name,dash,color],i)=><Sample key={name} name={name}>
      <path d="M4 17 Q26 4 48 10" fill="none" stroke={color} strokeWidth="2.5" strokeDasharray={dash||undefined}/>
      {i<3?<path d="M44 5l10 6-11 2z" fill={color}/>:<circle cx="48" cy="10" r="3" fill="#f5efdd" stroke={color}/>}
    </Sample>)}
    <Sample name="Support count"><path d="M3 12h50" stroke="#263f41"/><rect x="15" y="3" width="24" height="18" rx="2" fill="#fff5dd" stroke="#724523"/><text x="27" y="17" textAnchor="middle" fontSize="14">+1</text></Sample>
    <Sample name="Unsuccessful order"><path d="M22 6l12 12m0-12L22 18" stroke="#972e27" strokeWidth="3"/></Sample>
    <Sample name="Build"><rect x="14" y="4" width="27" height="16" rx="2" fill="#f7efde" stroke="#373629" strokeDasharray="4 2"/></Sample>
    <Sample name="Disband"><rect x="14" y="4" width="27" height="16" rx="2" fill="none" stroke="#922d29" strokeDasharray="4 2"/><path d="M17 18l21-12" stroke="#922d29" strokeWidth="2"/></Sample>
  </div>;
}
