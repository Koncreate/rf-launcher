import {formatBytes, formatSpeed} from "../util/format";
import type {PlanT, Progress, StatusViewT} from "../services/launcher";
import styles from "./HomeView.module.css";

interface Props {
  status: StatusViewT | null;
  channels: string[];
  onChannel: (ch: string) => void;
  onLaunch: () => void;
  onCheckUpdates: () => void;
  onUpdate: () => void;
  onRepair: () => void;
  plan: PlanT | null;
  progress: Record<string, Progress>;
  metrics: Record<string, any>;
  busy: boolean;
}

export function HomeView({
  status,
  channels,
  onChannel,
  onLaunch,
  onCheckUpdates,
  onUpdate,
  onRepair,
  plan,
  progress,
  metrics,
  busy,
}: Props) {
  const pending =
    plan?.files.filter((f) => f.state !== "fresh").length ?? 0;
  const hasUpdate = pending > 0;

  return (
    <div className={styles.wrap}>
      <header className={styles.header}>
        <div>
          <h2 className={styles.h}>Game</h2>
          <div className={styles.meta}>
            <span>
              Installed: <b>{status?.installed_version || "—"}</b>
            </span>
            <span>
              Latest: <b>{status?.latest_version || "—"}</b>
            </span>
            <span>
              Subscription: <b>{status?.subscription || "none"}</b>
            </span>
          </div>
        </div>
        <div className={styles.channel}>
          <label>Channel</label>
          <select
            value={status?.release_channel || channels[0]}
            onChange={(e) => onChannel(e.target.value)}
          >
            {channels.map((c) => (
              <option key={c} value={c}>
                {c}
              </option>
            ))}
          </select>
        </div>
      </header>

      <div className={styles.actions}>
        <button className={styles.play} onClick={onLaunch} disabled={busy}>
          ▶ Play
        </button>
        <button className={styles.ghost} onClick={onCheckUpdates} disabled={busy}>
          Check for updates
        </button>
        <button className={styles.ghost} onClick={onRepair} disabled={busy}>
          Repair
        </button>
      </div>

      {plan && (
        <section className={styles.panel}>
          <div className={styles.panelHead}>
            <div>
              <h3>Update plan — v{plan.version}</h3>
              <p className={styles.dim}>
                {pending} file(s) need updating · {formatBytes(plan.total_bytes)}{" "}
                total
              </p>
            </div>
            <button
              className={styles.update}
              onClick={onUpdate}
              disabled={busy || !hasUpdate}
            >
              {busy ? "Working…" : hasUpdate ? "Update now" : "Up to date"}
            </button>
          </div>

          {pending > 0 && (
            <ul className={styles.files}>
              {plan.files
                .filter((f) => f.state !== "fresh")
                .map((f) => (
                  <li key={f.path} className={styles.file}>
                    <span className={styles.fpath}>{f.path}</span>
                    <span className={styles.fsize}>{formatBytes(f.size)}</span>
                    <span
                      className={
                        f.state === "missing" ? styles.badgeMissing : styles.badgeStale
                      }
                    >
                      {f.state}
                    </span>
                    {progress[f.path] && (
                      <span className={styles.prog}>
                        {Math.round(
                          (progress[f.path].downloaded /
                            Math.max(1, progress[f.path].total)) *
                            100
                        )}
                        % · {formatSpeed(progress[f.path].speed)}
                      </span>
                    )}
                  </li>
                ))}
            </ul>
          )}
        </section>
      )}

      {Object.keys(progress).length > 0 && (
        <section className={styles.progress}>
          <h3>Activity</h3>
          {Object.values(progress).map((p) => (
            <div key={p.path} className={styles.bar}>
              <div className={styles.barHead}>
                <span>{p.path}</span>
                <span className={styles.barState}>{p.state}</span>
              </div>
              <div className={styles.track}>
                <div
                  className={styles.fill}
                  style={{
                    width: `${Math.min(
                      100,
                      (p.downloaded / Math.max(1, p.total)) * 100
                    )}%`,
                  }}
                />
              </div>
            </div>
          ))}
        </section>
      )}

      {/* Metrics strip (tally §13) */}
      {Object.keys(metrics).length > 0 && (
        <section className={styles.metrics}>
          <h3>Metrics</h3>
          <pre className={styles.metricsPre}>
            {JSON.stringify(metrics, null, 2)}
          </pre>
        </section>
      )}
    </div>
  );
}
