import { useState } from "react";
import { api } from "./localApi";
import { Atlas, locationName, type PublicBoard } from "./atlas/Atlas";

type Order = { source: string; action: string; subject?: string; target?: string };
type Unit = { type: string; location: string; retreats?: string[] };
export type OrdersView = {
  board: PublicBoard;
  result?: Report;
  game: { id: number; phaseNumber: number; kind: string; year:number; stage: string };
  seat: { units: Unit[]; centers: string[] };
  draft: Order[] | null; submitted: Order[] | null; locations: string[]; buildSites: string[];
  moveChoices?: Record<string, Record<string, string[]>>;
};
export type Report = { phaseNumber: number; winner?:string; orders: (Order & { power: string; outcome: string })[]; submissions: Record<string,Order[]>; adjustments?:Record<string,number> };
function OrderTable({label,orders,resolved=false,onRemove,busy}:{
  label:string; orders:(Order & {power?:string;outcome?:string})[]; resolved?:boolean;
  onRemove?:(source:string)=>void; busy?:boolean;
}) {
  return <div className="order-table-scroll"><table className="order-table" aria-label={label}>
    <thead><tr>{resolved && <th>Power</th>}<th>Source</th><th>Action</th>
      <th>Supported / convoyed unit</th><th>Destination</th>
      {resolved && <th>Outcome</th>}
      {!resolved && <th className="order-remove-cell" aria-label="Row actions"/>}</tr></thead>
    <tbody>{orders.map(o=>{
      const source=locationName(o.source);
      return <tr key={(o.power??"")+o.source}>{resolved && <td>{o.power}</td>}
        <td>{source}</td><td>{o.action.replaceAll("_"," ")}</td>
        <td>{o.subject?locationName(o.subject):"–"}</td><td>{o.target?locationName(o.target):"–"}</td>
        {resolved?<td>{o.outcome}</td>:<td className="order-remove-cell">{onRemove &&
          <button type="button" className="order-remove" disabled={busy} title={"Remove order from "+source}
            aria-label={"Remove order from "+source} onClick={()=>onRemove(o.source)}>&times;</button>}</td>}
      </tr>;
    })}</tbody>
  </table></div>;
}

export function RevealedOrders({ report }: { report?: Report }) {
  if (!report) return null;
  return <section><h2>Resolved orders: phase {report.phaseNumber}</h2>
    {report.orders.length === 0 ? <p>No orders submitted.</p> : <OrderTable label="Resolved orders" orders={report.orders} resolved/>}
    {Object.entries(report.submissions).filter(([,orders]) => orders.length === 0).map(([power]) =>
      <p key={power}>{power}: empty submission</p>)}
  </section>;
}

export function OrderEditor({ view }: { view: OrdersView }) {
  const [lines,setLines] = useState<Order[]>(view.draft ?? []);
  const [source,setSource] = useState("");
  const [showUnitMenu,setShowUnitMenu] = useState(false);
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
  const actions = building ? (source ? [source.endsWith("_l") ? "build_army" : "build_fleet"] : []) : winter ? ["disband"] : retreats ? ["retreat","disband"] :
    ["hold","move","support_hold","support_move","convoy","move_via_convoy"];
  const orderAction = actions.includes(action) ? action : actions[0];
  const needsTarget = ["retreat","move","support_move","convoy","move_via_convoy"].includes(orderAction);
  const needsSubject = ["support_hold","support_move","convoy"].includes(orderAction);
  const options = view.moveChoices?.[source] ?? {};
  const subjects = options[orderAction] ?? [];
  const choices = (ids:string[], locations=false) => ids.map(id => <option key={id} value={id}>{locations ? locationName(id) : id.replaceAll("_"," ")}</option>);
  const movement = orderAction === "move" || orderAction === "move_via_convoy";
  const destinations = movement ? (view.moveChoices?.[source]?.[orderAction] ?? []) :
    needsSubject ? options[orderAction+":"+subject] ?? [] :
    retreats ? (units.find(u => u.location === source)?.retreats ?? []) : [];
  const open = view.game.stage === "open_for_input";
  const idleWinter = open && winter && balance === 0;
  const selectingSubject = !!source && needsSubject && !subject;
  const adjustment = !winter ? undefined : building ? "build" as const : "disband" as const;
  const province = (id:string) => id.replace(/_(?:l|s|c\d+)$/, "");
  const pick = !open || idleWinter || busy ? undefined : {
    adjustment, source:winter ? "" : source,
    cancel: () => {setSource(""); setSubject(""); setTarget("");},
    label: !source ? "Source" : selectingSubject ? "Subject" : "Destination",
    locations: winter || !source ? sources : selectingSubject ? subjects : needsTarget ? destinations : [],
    choose: (id:string) => {
      if (winter) {
        const otherSites = lines.filter(line=>province(line.source)!==province(id));
        if (lines.some(line=>line.source===id)) {
          setLines(otherSites); setMessage("Adjustment removed."); setSource(""); return;
        }
        if (otherSites.length >= Math.abs(balance)) {
          setMessage("Remove a drafted adjustment before choosing another."); return;
        }
        setLines([...otherSites,{source:id,action:building ? (id.endsWith("_l")?"build_army":"build_fleet") : "disband"}]);
        setSource(""); setTarget(""); setSubject(""); setMessage("Unsaved changes.");
      }
      else if (!source) { setSource(id); setShowUnitMenu(true); setAction(retreats ? "retreat" : "move"); setSubject(""); setTarget(""); }
      else if (selectingSubject && orderAction==="support_hold") add("",id);
      else if (selectingSubject) setSubject(id);
      else if (movement || needsSubject || orderAction === "retreat") add(id);
      else setTarget(id);
    }
  };
  const atlas = <Atlas phase={view.game} board={view.board} caption={"Phase "+view.game.phaseNumber+" · "+view.game.stage.replaceAll("_"," ")} pick={pick}
    unitMenu={open && !winter && source && showUnitMenu && <div className="unit-menu" role="group" aria-label={"Orders for "+locationName(source)}>
      <strong>{locationName(source)}</strong>
      {actions.filter(a=>retreats || a==="hold" || options[a]?.length).map(a=><button key={a} aria-pressed={orderAction===a}
        onClick={()=>{setShowUnitMenu(false);if(a==="hold" || a==="disband"){setLines([...lines.filter(l=>l.source!==source),{source,action:a}]);setSource("");setMessage("Unsaved changes.");}
          else {setAction(a);setSubject("");setTarget("");}}}>{a.replaceAll("_"," ")}</button>)}
    </div>}
    controls={open && !idleWinter && <section aria-label={winter?"Map adjustments":"Map orders"}>
      {winter && <h3>{building?"Builds":"Disbands"}: {lines.length} / {Math.abs(balance)}</h3>}
      <button disabled={busy || !!source} onClick={()=>save("draft")}>Save draft</button>{" "}
      <button disabled={busy || !!source || (winter && !building && lines.length !== -balance)} onClick={()=>save("submit")}>Submit orders</button>
      <p role="status">{message}</p>
    </section>}
    orders={open ? lines : view.result?.phaseNumber===view.game.phaseNumber ? view.result.orders : []} />;
  if (idleWinter) {
    return <section>{atlas}<h2>Seat orders</h2>
      <p>No winter orders due. Units: {view.seat.units.length}. Supply centers: {view.seat.centers.length}.</p>
      <p>This seat has nothing to build or disband. Movement orders resume in spring.</p>
    </section>;
  }
  function completeSupports(draft:Order[]) {
    const completed=[...draft];
    for(const support of draft){
      if(support.action!=="support_move" || !support.subject || !support.target) continue;
      const moves=view.moveChoices?.[support.subject];
      if(!moves || completed.some(o=>o.source===support.subject)) continue;
      const targets=(moves.move ?? []).filter(id=>province(id)===province(support.target!));
      if(targets.length===1) completed.push({source:support.subject,action:"move",target:targets[0]});
    }
    return completed;
  }
  function add(destination = target, supported = subject) {
    const next = {source,action:orderAction,subject:needsSubject ? supported : undefined,target:needsTarget ? destination : undefined};
    const draft=[...lines.filter(line=>line.source!==source),next];
    const completed=orderAction==="support_move"?completeSupports(draft):draft;
    setLines(completed);
    setSource("");setSubject("");setTarget("");setMessage(completed.length>draft.length?"Matching move added to draft.":"Unsaved changes.");
  }
  async function save(mode:"draft"|"submit") {
    setBusy(true);
    try {
      const token = new URLSearchParams(location.hash.slice(1)).get("token");
      const effective=mode==="submit"?completeSupports(lines):lines;
      const response = await fetch(api + "/games/" + view.game.id + "/phases/" + view.game.phaseNumber + "/orders/" + mode,{
        method:"POST", headers:{"Content-Type":"application/json", Authorization:"Bearer " + token},body:JSON.stringify(effective)
      });
      if (!response.ok) throw new Error(response.status === 409 ? "Input is closed. Refresh to see the current phase." : await response.text());
      if (mode === "submit") {setLines(effective);setSubmitted(effective);}
      setMessage(mode === "submit" ? "Orders submitted." : "Draft saved.");
    } catch (error) { setMessage(error instanceof Error ? error.message : "Could not save orders."); }
    finally { setBusy(false); }
  }
  return <section>{atlas}<h2>Seat orders</h2>
    {winter && <p>{balance > 0 ? "Build allowance: " + balance : "Required disbands: " + -balance}</p>}
    {open && <fieldset disabled={busy}><legend>Order entry</legend>
      <label>{building?"Build site":"Source"} <select value={source} onChange={e=>{setSource(e.target.value);setSubject("");setTarget("");}}><option value="">Select location</option>{choices(sources,true)}</select></label>
      <label>Action <select disabled={building && !source} value={orderAction??""} onChange={e=>{setAction(e.target.value);setTarget("");setSubject("");}}>{building && !source && <option value="">Select a build site</option>}{choices(actions)}</select></label>
      {needsSubject && <label>Supported or convoyed unit <select value={subject} onChange={e=>{setSubject(e.target.value);setTarget("");}}><option value="">Select unit</option>{subjects.map(id=><option key={id} value={id}>{view.board.units.find(u=>u.location===id)?.type} in {locationName(id)}</option>)}</select></label>}
      {needsTarget && <label>Destination <select value={target} onChange={e=>setTarget(e.target.value)}><option value="">Select location</option>{choices(destinations,true)}</select></label>}
      <button disabled={!source || (needsTarget && !destinations.includes(target)) || (needsSubject && !subject)} onClick={()=>add()}>Add or replace order</button>
    </fieldset>}
    <h3>Draft</h3>{lines.length===0 ? <p>No draft orders.</p> :
      <OrderTable label="Draft orders" orders={lines} busy={busy} onRemove={open?id=>{
        setLines(lines.filter(line=>line.source!==id));setMessage("Unsaved changes.");
      }:undefined}/>}
    {open && <div className="order-actions"><button disabled={busy || !!source} onClick={()=>save("draft")}>Save draft</button>
      <button disabled={busy || !!source} onClick={()=>save("submit")}>Submit orders</button></div>}
    <p role="status">{message}</p><h3>Last submission</h3>
    {submitted === null ? <p>Not submitted.</p> : submitted.length===0 ? <p>Empty submission.</p> : <OrderTable label="Last submission" orders={submitted}/>}
  </section>;
}
