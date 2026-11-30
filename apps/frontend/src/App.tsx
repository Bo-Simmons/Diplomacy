import { useEffect, useState } from "react";

type HealthResponse = {
  service: string;
  status: string;
  version: string;
  database: {
    status: string;
    serverTime?: string;
  };
  migrations: {
    knownCount: number;
    appliedDuringBoot: number;
    alreadyAppliedCount: number;
    latestVersion?: string;
  };
  startedAt: string;
};

type LoadState =
  | { status: "loading" }
  | { status: "ready"; health: HealthResponse }
  | { status: "error"; message: string };

const apiBaseURL = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

export function App() {
  const [loadState, setLoadState] = useState<LoadState>({ status: "loading" });

  useEffect(() => {
    let shouldIgnoreResponse = false;

    async function loadBackendHealth() {
      try {
        const response = await fetch(`${apiBaseURL}/health`);
        if (!response.ok) {
          throw new Error(`Backend returned ${response.status}`);
        }

        const health = (await response.json()) as HealthResponse;
        if (!shouldIgnoreResponse) {
          setLoadState({ status: "ready", health });
        }
      } catch (error) {
        if (!shouldIgnoreResponse) {
          const message = error instanceof Error ? error.message : "Unknown backend error";
          setLoadState({ status: "error", message });
        }
      }
    }

    void loadBackendHealth();

    return () => {
      shouldIgnoreResponse = true;
    };
  }, []);

  return (
    <main className="page-shell">
      <section className="status-panel">
        <p className="eyebrow">Platform MVP</p>
        <h1>Local scaffold</h1>
        <p className="summary">
          Phase 0 proves that the frontend, backend, and PostgreSQL can run together locally before
          gameplay features are added.
        </p>

        <BackendStatus loadState={loadState} />
      </section>
    </main>
  );
}

function BackendStatus({ loadState }: { loadState: LoadState }) {
  if (loadState.status === "loading") {
    return <p className="status-message">Checking backend health...</p>;
  }

  if (loadState.status === "error") {
    return (
      <div className="status-card status-card-error">
        <h2>Backend unavailable</h2>
        <p>{loadState.message}</p>
      </div>
    );
  }

  const { health } = loadState;

  return (
    <div className="status-card">
      <h2>Backend connected</h2>
      <dl>
        <div>
          <dt>Service</dt>
          <dd>{health.service}</dd>
        </div>
        <div>
          <dt>API status</dt>
          <dd>{health.status}</dd>
        </div>
        <div>
          <dt>Database</dt>
          <dd>{health.database.status}</dd>
        </div>
        <div>
          <dt>Latest migration</dt>
          <dd>{health.migrations.latestVersion ?? "none"}</dd>
        </div>
        <div>
          <dt>Known migrations</dt>
          <dd>{health.migrations.knownCount}</dd>
        </div>
      </dl>
    </div>
  );
}
