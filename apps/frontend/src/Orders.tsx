import { useState } from "react";
import { api } from "./localApi";

type Order = { source: string; action: string; subject?: string; target?: string };
type Unit = { type: string; location: string; retreats?: string[] };
export type OrdersView = {
  game: { id: number; phaseNumber: number; kind: string; stage: string };
  seat: { units: Unit[]; centers: string[] };
  draft: Order[] | null; submitted: Order[] | null; locations: string[]; buildSites: string[];
  moveChoices?: Record<string, Record<string, string[]>>;
};
export type Report = { phaseNumber: number; orders: (Order & { power: string; outcome: string })[]; submissions: Record<string,Order[]>; adjustments?:Record<string,number> };
const describe = (o: Order) => [o.source, o.action.replaceAll("_"," "), o.subject, o.target].filter(Boolean).join(" · ");

export function RevealedOrders({ report }: { report?: Report }) {
  if (!report) return null;
  return <section><h2>Resolved orders: phase {report.phaseNumber}</h2>
    {report.orders.length === 0 ? <p>No orders submitted.</p> : <ul>{report.orders.map(o =>
      <li key={o.power + o.source}>{o.power}: {describe(o)} · <strong>{o.outcome}</strong></li>)}</ul>}
    {Object.entries(report.submissions).filter(([,orders]) => orders.length === 0).map(([power]) =>
      <p key={power}>{power}: empty submission</p>)}
  </section>;
}

export function OrderEditor({ view }: { view: OrdersView }) {
  const [lines,setLines] = useState<Order[]>(view.draft ?? []);
  const [source,setSource] = useState("");
  const [action,setAction] = useState("");
  const [target,setTarget] = useState("");
  const [subject,setSubject] = useState("");
  const [message,setMessage] = useState("");
  const [busy,setBusy] = useState(false);
  const [submitted,setSubmitted] = useState(view.submitted);
  const winter = view.game.kind === "winter_adjustments";
  const retreats = view.game.kind.endsWith("_retreats");
  const balance = view.seat.centers.length - view.seat.units.length;
  const building = winter && balance > 0;
  const units = view.seat.units.filter(u => Boolean(u.retreats) === retreats);
  const sources = building ? view.buildSites : units.map(u => u.location);
  const actions = building ? [source.endsWith("_l") ? "build_army" : "build_fleet"] : winter ? ["disband"] : retreats ? ["retreat","disband"] :
    ["hold","move","support_hold","support_move","convoy","move_via_convoy"];
  const orderAction = actions.includes(action) ? action : actions[0];
  const needsTarget = ["retreat","move","support_move","convoy","move_via_convoy"].includes(orderAction);
  const needsSubject = ["support_hold","support_move","convoy"].includes(orderAction);
  const choices = (ids:string[]) => ids.map(id => <option key={id} value={id}>{id.replaceAll("_"," ")}</option>);
  const movement = orderAction === "move" || orderAction === "move_via_convoy";
  const destinations = movement ? (view.moveChoices?.[source]?.[orderAction] ?? []) :
    retreats ? (units.find(u => u.location === source)?.retreats ?? []) : view.locations;
  const open = view.game.stage === "open_for_input";
  if (open && winter && balance === 0) {
    return <section><h2>Seat orders</h2>
      <p>No winter orders due. Units: {view.seat.units.length}. Supply centers: {view.seat.centers.length}.</p>
      <p>This seat has nothing to build or disband. Movement orders resume in spring.</p>
    </section>;
  }
  function add() {
    const next = {source,action:orderAction,subject:needsSubject ? subject : undefined,target:needsTarget ? target : undefined};
    setLines([...lines.filter(line => line.source !== source),next]);
    setSource("");setSubject("");setTarget("");setMessage("Unsaved changes.");
  }
  async function save(mode:"draft"|"submit") {
    setBusy(true);
    try {
      const token = new URLSearchParams(location.hash.slice(1)).get("token");
      const response = await fetch(api + "/games/" + view.game.id + "/phases/" + view.game.phaseNumber + "/orders/" + mode,{
        method:"POST", headers:{"Content-Type":"application/json", Authorization:"Bearer " + token},body:JSON.stringify(lines)
      });
      if (!response.ok) throw new Error(response.status === 409 ? "Input is closed. Refresh to see the current phase." : await response.text());
      if (mode === "submit") setSubmitted(lines);
      setMessage(mode === "submit" ? "Orders submitted." : "Draft saved.");
    } catch (error) { setMessage(error instanceof Error ? error.message : "Could not save orders."); }
    finally { setBusy(false); }
  }
  return <section><h2>Seat orders</h2>
    {winter && <p>{balance > 0 ? "Build allowance: " + balance : "Required disbands: " + -balance}</p>}
    {open && <fieldset disabled={busy}><legend>Order entry</legend>
      <label>Source <select value={source} onChange={e=>{setSource(e.target.value);setTarget("");}}><option value="">Select location</option>{choices(sources)}</select></label>
      <label>Action <select value={orderAction} onChange={e=>{setAction(e.target.value);setTarget("");setSubject("");}}>{choices(actions)}</select></label>
      {needsSubject && <label>Supported or convoyed unit <select value={subject} onChange={e=>setSubject(e.target.value)}><option value="">Select location</option>{choices(view.locations)}</select></label>}
      {needsTarget && <label>Destination <select value={target} onChange={e=>setTarget(e.target.value)}><option value="">Select location</option>{choices(destinations)}</select></label>}
      <button disabled={!source || (needsTarget && !destinations.includes(target)) || (needsSubject && !subject)} onClick={add}>Add or replace order</button>
    </fieldset>}
    <h3>Draft</h3>{lines.length===0 ? <p>No draft orders.</p> : <ul>{lines.map(o=><li key={o.source}>{describe(o)} {open && <button disabled={busy} onClick={()=>{setLines(lines.filter(line=>line!==o));setMessage("Unsaved changes.");}}>Remove</button>}</li>)}</ul>}
    {open && <div className="order-actions"><button disabled={busy || !!source} onClick={()=>save("draft")}>Save draft</button>
      <button disabled={busy || !!source} onClick={()=>save("submit")}>Submit orders</button></div>}
    <p role="status">{message}</p><h3>Last submission</h3>
    {submitted === null ? <p>Not submitted.</p> : submitted.length===0 ? <p>Empty submission.</p> : <ul>{submitted.map(o=><li key={o.source}>{describe(o)}</li>)}</ul>}
  </section>;
}
