// Typed service layer over the generated Wails bindings (see
// ../wailsjs/go/main/App). This is the single place the UI talks to Go.
import {
  ApplyUpdate,
  AuthStatus,
  GetChannels,
  GetConfig,
  GetMetrics,
  GetStatus,
  Launch,
  Logout,
  Plan,
  Repair,
  SaveConfig,
  SetChannel,
  SetInstallPath,
  SetSession,
} from "../../wailsjs/go/main/App";
import * as runtime from "../../wailsjs/runtime/runtime";
import {config, launcher, main} from "../../wailsjs/go/models";

export type AuthStatusT = main.AuthStatus;
export type StatusViewT = main.StatusView;
export type ConfigT = config.Config;
export type PlanT = launcher.Plan;
export type PlanFileT = launcher.PlanFile;

export interface Progress {
  path: string;
  downloaded: number;
  total: number;
  speed: number;
  state: string;
  error?: string;
}

export const launcherApi = {
  authStatus: () => AuthStatus() as Promise<AuthStatusT>,
  setSession: (token: string, expiresIn: number, provider: string) =>
    SetSession(token, expiresIn, provider),
  logout: () => Logout(),
  getChannels: () => GetChannels() as Promise<string[]>,
  setChannel: (ch: string) => SetChannel(ch),
  getStatus: () => GetStatus() as Promise<StatusViewT>,
  getConfig: () => GetConfig() as Promise<ConfigT>,
  saveConfig: (c: ConfigT) => SaveConfig(c),
  plan: () => Plan() as Promise<PlanT>,
  applyUpdate: () => ApplyUpdate(),
  repair: () => Repair(),
  launch: () => Launch() as Promise<string>,
  setInstallPath: (p: string) => SetInstallPath(p),
  getMetrics: () => GetMetrics(),
};

// onDownloadProgress subscribes to download:progress events from Go (§13, §14).
export function onDownloadProgress(cb: (p: Progress) => void): () => void {
  const handler = (p: Progress) => cb(p);
  runtime.EventsOn("download:progress", handler);
  return () => runtime.EventsOff("download:progress");
}