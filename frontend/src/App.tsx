import {useEffect, useState} from "react";
import styles from "./App.module.css";
import {launcherApi, onDownloadProgress, type AuthStatusT, type ConfigT, type PlanT, type Progress, type StatusViewT} from "./services/launcher";
import {LoginView} from "./components/LoginView";
import {HomeView} from "./components/HomeView";
import {SettingsView} from "./components/SettingsView";

type View = "home" | "settings";

export default function App() {
  const [auth, setAuth] = useState<AuthStatusT | null>(null);
  const [channels, setChannels] = useState<string[]>([]);
  const [view, setView] = useState<View>("home");
  const [status, setStatus] = useState<StatusViewT | null>(null);
  const [config, setConfig] = useState<ConfigT | null>(null);
  const [plan, setPlan] = useState<PlanT | null>(null);
  const [progress, setProgress] = useState<Record<string, Progress>>({});
  const [metrics, setMetrics] = useState<Record<string, any>>({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function fetchMetrics() {
    try {
      const m = await launcherApi.getMetrics();
      setMetrics(m);
    } catch {
      // ignore: metrics are optional
    }
  }

  async function refreshAuth() {
    const a = await launcherApi.authStatus();
    setAuth(a);
    if (a.authenticated) {
      loadAll();
    }
  }

  async function loadAll() {
    try {
      const [ch, st, cfg] = await Promise.all([
        launcherApi.getChannels(),
        launcherApi.getStatus(),
        launcherApi.getConfig(),
      ]);
      setChannels(ch);
      setStatus(st);
      setConfig(cfg);
      await fetchMetrics();
    } catch (e) {
      setError(String(e));
    }
  }

  useEffect(() => {
    refreshAuth().catch((e) => setError(String(e)));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function handleProgress(p: Progress) {
    setProgress((prev) => ({...prev, [p.path]: p}));
  }

  useEffect(() => {
    // subscribe to download progress events from Go
    const unsub = onDownloadProgress(handleProgress);
    return () => unsub();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function onLogin(token: string, provider: string, expiresIn: number) {
    await launcherApi.setSession(token, expiresIn, provider);
    await refreshAuth();
  }

  async function onLogout() {
    await launcherApi.logout();
    setAuth({authenticated: false, provider: "", user_id: ""});
    setStatus(null);
    setPlan(null);
    setProgress({});
  }

  async function onChannel(ch: string) {
    await launcherApi.setChannel(ch);
    await loadAll();
    setPlan(null);
  }

  async function checkUpdates() {
    setBusy(true);
    setError(null);
    try {
      const p = await launcherApi.plan();
      setPlan(p);
    } catch (e) {
      setError(String(e));
    } finally {
      setBusy(false);
    }
  }

  async function runUpdate() {
    setBusy(true);
    setError(null);
    setProgress({});
    try {
      await launcherApi.applyUpdate();
      await loadAll();
      await fetchMetrics();
      setPlan(null);
    } catch (e) {
      setError(String(e));
    } finally {
      setBusy(false);
    }
  }

  async function runRepair() {
    setBusy(true);
    setError(null);
    setProgress({});
    try {
      await launcherApi.repair();
      await loadAll();
      await fetchMetrics();
    } catch (e) {
      setError(String(e));
    } finally {
      setBusy(false);
    }
  }

  async function runLaunch() {
    setError(null);
    try {
      const exe = await launcherApi.launch();
      setStatus((s) => (s ? {...s} : s));
      void exe;
    } catch (e) {
      setError(String(e));
    }
  }

  async function onSaveConfig(c: ConfigT) {
    await launcherApi.saveConfig(c);
    setConfig(c);
  }

  if (!auth || !auth.authenticated) {
    return <LoginView onLogin={onLogin} error={error} />;
  }

  return (
    <div className={styles.shell}>
      <aside className={styles.sidebar}>
        <div className={styles.brand}>Rhodesian Front Launcher</div>
        <nav className={styles.nav}>
          <button
            className={view === "home" ? styles.navActive : styles.navBtn}
            onClick={() => setView("home")}
          >
            Home
          </button>
          <button
            className={view === "settings" ? styles.navActive : styles.navBtn}
            onClick={() => setView("settings")}
          >
            Settings
          </button>
        </nav>
        <button className={styles.logout} onClick={onLogout}>
          Log out
        </button>
      </aside>

      <main className={styles.main}>
        {error && <div className={styles.banner}>{error}</div>}
        {view === "home" && (
          <HomeView
            status={status}
            channels={channels}
            onChannel={onChannel}
            onLaunch={runLaunch}
            onCheckUpdates={checkUpdates}
            onUpdate={runUpdate}
            onRepair={runRepair}
            plan={plan}
            progress={progress}
            metrics={metrics}
            busy={busy}
          />
        )}
        {view === "settings" && config && (
          <SettingsView config={config} onSave={onSaveConfig} />
        )}
      </main>
    </div>
  );
}
