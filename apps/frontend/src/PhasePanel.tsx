import { useState } from "react";
import { adminHeaders, postAdmin, read } from "./localApi";
import { Atlas } from "./atlas/Atlas";

export type PhaseEvent = { id: number; phaseNumber: number; phaseKind: string; year: number; kind: string; recordedAt: string };
type Position = {
  territory:Record<string,string>;
  units: { id: number; type: string; location: string; seatId: number; retreats?:string[] }[];
  centers: { province: string; seatId: number | null }[];
};

const controls: Record<string, [string, string]> = {
  open_for_input: ["lock", "Lock input"],
  input_locked: ["start-resolution", "Start resolution"],
  resolving: ["resolve", "Resolve and reveal"],
  resolved_revealed: ["open-next", "Open next phase"],
};

export function PhasePanel({ game, events, seats, refresh, finished }: {
  finished:boolean;
  game: { id: number; phaseNumber: number; stage: string };
  events: PhaseEvent[];
  seats: { id: number; name: string; power:string }[];
  refresh: () => Promise<void>;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [snapshot, setSnapshot] = useState<{ number: number; position: Position }>();
  const path = "/admin/games/" + game.id + "/phases/";
  const snapshotPhase=events.find(event=>event.phaseNumber===snapshot?.number);
  const control = controls[game.stage];
  const names = new Map(seats.map(seat => [seat.id, seat.name]));
  const powers = new Map(seats.map(seat => [seat.id, seat.power]));

  async function advance(action: string) {
    setBusy(true);
    setError("");
    try {
      const response = await postAdmin(path + game.phaseNumber + "/" + action);
      if (response.status === 409) await refresh();
      if (!response.ok) throw new Error((await response.text()).trim() || `Phase update failed (HTTP ${response.status}).`);
      await refresh();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not update the phase.");
    } finally {
      setBusy(false);
    }
  }

  async function inspect(number: number) {
    setBusy(true);
    setError("");
    try {
      const position = await read<Position>(path + number + "/snapshot", adminHeaders);
      setSnapshot({ number, position });
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Could not load snapshot.");
    } finally {
      setBusy(false);
    }
  }

  return <section aria-label="Phase controls and history">
    {control && !finished && <button disabled={busy} onClick={() => advance(control[0])}>{control[1]}</button>}
    {error && <p role="alert">{error}</p>}
    <h2>Phase history</h2>
    <ol className="phase-events">{events.map(event => <li key={event.id}>
      <span>{event.year} {event.phaseKind.replaceAll("_", " ")}: {event.kind.replace("phase.", "").replaceAll("_", " ")}</span>
      <time dateTime={event.recordedAt}>{new Date(event.recordedAt).toLocaleTimeString()}</time>
      {event.kind === "phase.resolved_revealed" &&
        <button disabled={busy} onClick={() => inspect(event.phaseNumber)}>Inspect snapshot {event.phaseNumber}</button>}
    </li>)}</ol>
    {snapshot && <section aria-label="Board snapshot">
      <h3>Board snapshot: phase {snapshot.number}</h3>
      <Atlas phase={snapshotPhase && {kind:snapshotPhase.phaseKind,year:snapshotPhase.year}} caption={"Frozen position · Phase "+snapshot.number} board={{
        territory:snapshot.position.territory,
        centers:Object.fromEntries(snapshot.position.centers.map(c=>[c.province,powers.get(c.seatId??0)??""])),
        units:snapshot.position.units.map(u=>({...u,power:powers.get(u.seatId)!,dislodged:!!u.retreats}))
      }} />
      <div className="holdings"><div><h4>Units</h4><ul>{snapshot.position.units.map(unit =>
        <li key={unit.id}>{names.get(unit.seatId)} {unit.type} <code>{unit.location}</code>{unit.retreats && " (dislodged)"}</li>)}</ul></div>
        <div><h4>Supply centers</h4><ul>{snapshot.position.centers.map(center =>
          <li key={center.province}><code>{center.province}</code>: {center.seatId === null ? "Neutral" : names.get(center.seatId)}</li>)}</ul></div>
      </div>
      <button onClick={() => setSnapshot(undefined)}>Close snapshot</button>
    </section>}
  </section>;
}
