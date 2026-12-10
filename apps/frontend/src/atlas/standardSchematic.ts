// Presentation only. Rows retain the broad European layout; touching tiles
// do not define movement. Each playable province appears once.
const rows = [
  ".   .   .   NRG .   .   .   .   BAR .   .   .   .   .",
  ".   .   .   .   .   .   NWY SWE .   .   FIN STP .   .",
  "NAT .   CLY EDI .   .   .   .   BOT .   .   .   MOS .",
  ".   .   LVP YOR .   NTH SKA .   BAL LVN .   .   .   .",
  ".   IRI WAL LON .   HEL DEN .   PRU .   WAR .   .   .",
  ".   .   ENG .   HOL KIE BER SIL .   .   .   UKR .   .",
  "MID .   BRE PIC BEL RUH MUN BOH .   GAL .   SEV .   .",
  ".   .   GAS PAR BUR .   TYR VIE BUD RUM .   BLA .   .",
  ".   POR SPA .   MAR PIE VEN .   TRI SER BUL CON ANK ARM",
  ".   .   .   WES GOL TUS .   ADR ALB .   GRE .   SMY .",
  ".   .   NAF .   .   TYS ROM APU .   ION .   AEG .   SYR",
  ".   .   .   .   TUN .   .   NAP .   .   .   EAS .   .",
];

export const schematicTiles = new Map(rows.flatMap((row,y)=>row.trim().split(/\s+/).flatMap((code,x)=>
  code==="."?[]:[[code,[55+x*108,90+y*108]] as const])));

export function schematicPath(x:number,y:number){
  return `M${x-51} ${y-50}h102v100h-102z`;
}

export function schematicLocation(location:string, coastCount:number, x:number,y:number):number[]{
  if(location.endsWith("_s"))return [x,y+15];
  if(location.endsWith("_l"))return [x,y+1];
  if(coastCount===1)return [x,y+32];
  return [x+(location.endsWith("_c1")?-24:24),y+32];
}
