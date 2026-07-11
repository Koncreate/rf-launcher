import {useState} from "react";
import type {ConfigT} from "../services/launcher";
import styles from "./SettingsView.module.css";

interface Props {
  config: ConfigT;
  onSave: (c: ConfigT) => void;
}

export function SettingsView({config, onSave}: Props) {
  const [draft, setDraft] = useState<ConfigT>(config);
  const [saved, setSaved] = useState(false);

  function set<K extends keyof ConfigT>(section: K, patch: Partial<ConfigT[K]>) {
    setDraft((d) => ({
      ...d,
      [section]: {...(d[section] as object), ...patch},
    } as ConfigT));
    setSaved(false);
  }

  function save() {
    onSave(draft);
    setSaved(true);
  }

  return (
    <div className={styles.wrap}>
      <h2 className={styles.h}>Settings</h2>

      <section className={styles.section}>
        <h3>General</h3>
        <label className={styles.row}>
          <input
            type="checkbox"
            checked={draft.general.launch_on_startup}
            onChange={(e) => set("general", {launch_on_startup: e.target.checked})}
          />
          Launch on startup
        </label>
        <label className={styles.row}>
          <input
            type="checkbox"
            checked={draft.general.auto_update}
            onChange={(e) => set("general", {auto_update: e.target.checked})}
          />
          Auto update
        </label>
        <label className={styles.row}>
          <input
            type="checkbox"
            checked={draft.general.close_to_tray}
            onChange={(e) => set("general", {close_to_tray: e.target.checked})}
          />
          Close to tray
        </label>
      </section>

      <section className={styles.section}>
        <h3>Downloads</h3>
        <label className={styles.field}>
          Download limit (KB/s, 0 = unlimited)
          <input
            type="number"
            value={draft.downloads.download_limit}
            onChange={(e) =>
              set("downloads", {download_limit: Number(e.target.value)})
            }
          />
        </label>
        <label className={styles.field}>
          Parallel downloads
          <input
            type="number"
            value={draft.downloads.parallel_downloads}
            onChange={(e) =>
              set("downloads", {parallel_downloads: Number(e.target.value)})
            }
          />
        </label>
        <label className={styles.field}>
          Cache size (MB)
          <input
            type="number"
            value={draft.downloads.cache_size}
            onChange={(e) => set("downloads", {cache_size: Number(e.target.value)})}
          />
        </label>
      </section>

      <section className={styles.section}>
        <h3>Game</h3>
        <label className={styles.field}>
          Launch arguments
          <input
            type="text"
            value={draft.game.launch_arguments}
            onChange={(e) => set("game", {launch_arguments: e.target.value})}
          />
        </label>
        <label className={styles.field}>
          Graphics preset
          <select
            value={draft.game.graphics_preset}
            onChange={(e) => set("game", {graphics_preset: e.target.value})}
          >
            {["low", "medium", "high", "ultra"].map((p) => (
              <option key={p} value={p}>
                {p}
              </option>
            ))}
          </select>
        </label>
        <label className={styles.row}>
          <input
            type="checkbox"
            checked={draft.game.verify_on_startup}
            onChange={(e) => set("game", {verify_on_startup: e.target.checked})}
          />
          Verify on startup
        </label>
      </section>

      <section className={styles.section}>
        <h3>Advanced</h3>
        <label className={styles.field}>
          Log level
          <select
            value={draft.advanced.log_level}
            onChange={(e) => set("advanced", {log_level: e.target.value})}
          >
            {["debug", "info", "warn", "error"].map((l) => (
              <option key={l} value={l}>
                {l}
              </option>
            ))}
          </select>
        </label>
        <label className={styles.row}>
          <input
            type="checkbox"
            checked={draft.advanced.crash_upload}
            onChange={(e) => set("advanced", {crash_upload: e.target.checked})}
          />
          Upload crash logs (with consent)
        </label>
      </section>

      <div className={styles.footer}>
        {saved && <span className={styles.saved}>Saved</span>}
        <button className={styles.btn} onClick={save}>
          Save settings
        </button>
      </div>
    </div>
  );
}
