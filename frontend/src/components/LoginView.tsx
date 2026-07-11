import {useState} from "react";
import styles from "./LoginView.module.css";

interface Props {
  onLogin: (token: string, provider: string, expiresIn: number) => void;
  error: string | null;
}

const PROVIDERS = ["email", "google", "discord", "steam", "passkey"];

// Scaffold login. In production the Clerk hosted UI runs in the webview and
// returns a JWT; here we accept a dev token so the launcher is testable
// without a live Clerk tenant (spec §6).
export function LoginView({onLogin, error}: Props) {
  const [token, setToken] = useState("");
  const [provider, setProvider] = useState("email");
  const [expiresIn, setExpiresIn] = useState(3600);

  function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!token.trim()) return;
    onLogin(token.trim(), provider, expiresIn);
  }

  return (
    <div className={styles.wrap}>
      <div className={styles.card}>
        <h1 className={styles.title}>Rhodesian Front Launcher</h1>
        <p className={styles.sub}>Sign in to access your games.</p>

        <form onSubmit={submit} className={styles.form}>
          <label className={styles.label}>Provider</label>
          <select
            className={styles.input}
            value={provider}
            onChange={(e) => setProvider(e.target.value)}
          >
            {PROVIDERS.map((p) => (
              <option key={p} value={p}>
                {p}
              </option>
            ))}
          </select>

          <label className={styles.label}>Clerk JWT (dev)</label>
          <textarea
            className={styles.textarea}
            value={token}
            onChange={(e) => setToken(e.target.value)}
            placeholder="Paste Clerk session JWT…"
            rows={4}
          />

          <label className={styles.label}>Expires in (seconds)</label>
          <input
            className={styles.input}
            type="number"
            value={expiresIn}
            onChange={(e) => setExpiresIn(Number(e.target.value))}
          />

          {error && <div className={styles.error}>{error}</div>}

          <button className={styles.btn} type="submit" disabled={!token.trim()}>
            Sign in
          </button>
        </form>

        <p className={styles.note}>
          Production: Clerk JS handles email, Google, Discord, Steam, and
          passkeys in a hosted webview; the resulting JWT is handed to{" "}
          <code>SetSession</code>.
        </p>
      </div>
    </div>
  );
}
