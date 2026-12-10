import { useEffect, useState } from "react";
import { Health } from "./Health";
import { Atlas, type PublicBoard } from "./atlas/Atlas";
import { OrderEditor, RevealedOrders, type OrdersView, type Report } from "./Orders";
import { PhasePanel, type PhaseEvent } from "./PhasePanel";
import { adminHeaders, postAdmin, read } from "./localApi";

type Game = { id: number; createdAt: string; phaseNumber: number; year: number; kind: string; stage: string };
type Seat = {
  id: number; name: string; power:string;
  units: { id: number; type: string; location: string; retreats?: string[] }[];
  centers: string[];
};
type AdminView = { board:PublicBoard; game: Game; seats: (Seat & { token: string; submitted: boolean })[]; neutralCenters: string[]; events: PhaseEvent[]; result?:Report };
type ParticipantView = OrdersView & { game: Game; seat: Seat; result?:Report };
type Page =
  | { kind: "list"; games: Game[] }
  | { kind: "admin"; view: AdminView }
  | { kind: "seat"; view: ParticipantView };

function label(id: string) {
  return id.replaceAll("_", " ").replace(/^./, first => first.toUpperCase());
}

import { SlotProof } from "./atlas/Atlas";
import { MapEditor } from "./atlas/MapEditor";

export function App() {
  if (new URLSearchParams(location.search).has("map-editor")) return <MapEditor/>;
  if (new URLSearchParams(location.search).has("slot-proof")) return <SlotProof/>;
  const query = new URLSearchParams(window.location.search);
  if (query.has("status")) return <Health />;
  return <Workspace gameID={query.get("game")} participant={query.has("seat")} />;
}

function Workspace({ gameID, participant }: { gameID: string | null; participant: boolean }) {
  const [page, setPage] = useState<Page>();
  const [error, setError] = useState("");
  const [creating, setCreating] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    const signal = controller.signal;
    async function load() {
      if (participant) {
        const token = new URLSearchParams(window.location.hash.slice(1)).get("token");
        if (!token || !gameID) throw new Error("This seat link is incomplete.");
        const view = await read<ParticipantView>("/games/" + encodeURIComponent(gameID) + "/seat", { Authorization: "Bearer " + token }, signal);
        setPage({ kind: "seat", view });
      } else if (gameID) {
        const view = await read<AdminView>("/admin/games/" + encodeURIComponent(gameID), adminHeaders, signal);
        setPage({ kind: "admin", view });
      } else {
        setPage({ kind: "list", games: await read<Game[]>("/admin/games", adminHeaders, signal) });
      }
    }
    load().catch(reason => { if (!signal.aborted) setError(String(reason.message ?? reason)); });
    return () => controller.abort();
  }, [gameID, participant]);

  async function createGame() {
    setCreating(true);
    setError("");
    try {
      const response = await postAdmin("/admin/games");
      if (!response.ok) throw new Error(await response.text());
      const game = await response.json() as { id: number };
      window.location.assign("?game=" + game.id);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Could not create game.");
      setCreating(false);
    }
  }

  return <main className="workspace">
    <header><strong>Diplomacy</strong><span>{participant ? "Seat view" : "Local operator"}</span>
      {participant && gameID && <nav><a href={"?game=" + encodeURIComponent(gameID)} target="_blank" rel="noreferrer">Open operator view</a></nav>}
      {!participant && <nav><a href="/">Games</a><a href="?status">System status</a></nav>}
    </header>
    {error && <p role="alert">{error}</p>}
    {!page && !error && <p role="status">Loading...</p>}
    {page?.kind === "list" && <>
      <div className="section-title"><h1>Local games</h1>
        <button disabled={creating} onClick={createGame}>{creating ? "Creating..." : "Create standard game"}</button>
      </div>
      {page.games.length === 0 ? <p>No local games yet.</p> :
        <ul className="games">{page.games.map(game => <li key={game.id}>
          <a href={"?game=" + game.id}>Game {game.id}</a>
          <span>{label(game.kind)} {game.year}</span>
          <time dateTime={game.createdAt}>{new Date(game.createdAt).toLocaleString()}</time>
        </li>)}</ul>}
    </>}
    {page && page.kind !== "list" && <>
      <h1>Game {page.view.game.id}</h1>
      {page.view.result?.winner && <h2>{label(page.view.result.winner)} wins a solo victory</h2>}
      <p className="phase">{label(page.view.game.kind)} {page.view.game.year} · {label(page.view.game.stage)}</p>
      {page.kind === "admin" ? <>
        <Atlas phase={page.view.game} board={page.view.board} caption={"Phase "+page.view.game.phaseNumber+" · Live position"} orders={page.view.result?.phaseNumber===page.view.game.phaseNumber?page.view.result.orders:[]} />
        <PhasePanel finished={!!page.view.result?.winner} game={page.view.game} events={page.view.events} seats={page.view.seats}
          refresh={async () => setPage({ kind: "admin", view: await read<AdminView>("/admin/games/" + page.view.game.id, adminHeaders) })} />
        <h2>Seats</h2>
        <div className="seat-list">{page.view.seats.map(seat => <section key={seat.id}>
          <h3>{seat.name}</h3><p>{seat.submitted ? "Orders submitted" : "Not submitted"}</p><Holdings seat={seat} />
          <a href={"?game=" + page.view.game.id + "&seat#token=" + encodeURIComponent(seat.token)} target="_blank" rel="noreferrer">Open {seat.name} seat</a>
        </section>)}</div>
        <h2>Neutral centers</h2><Identifiers values={page.view.neutralCenters} />
      </> : <section><h2>{page.view.seat.name}</h2><OrderEditor view={page.view} /><Holdings seat={page.view.seat} /></section>}
      <RevealedOrders report={page.view.result} />
    </>}
  </main>;
}

function Identifiers({ values }: { values: string[] }) {
  return <ul>{values.map(value => <li key={value}><code>{value}</code></li>)}</ul>;
}

function Holdings({ seat }: { seat: Seat }) {
  return <div className="holdings"><div><h4>Units</h4>
    <ul>{seat.units.map(unit => <li key={unit.id}>{label(unit.type)} <code>{unit.location}</code>{unit.retreats && " (dislodged)"}</li>)}</ul>
  </div><div><h4>Controlled centers</h4><Identifiers values={seat.centers} /></div></div>;
}
