import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { ToastContainer, toast } from "react-toastify";
import "react-toastify/dist/ReactToastify.css";
import type { AuthenticatedUser } from "../api/auth";
import {
  apiKeys as initialKeys,
  configVersions as initialVersions,
  replicas as initialReplicas,
  routes as initialRoutes,
  type ApiKey,
  type ConfigVersion,
  type Replica,
  type Route,
} from "../data/mock";

export type Theme = "light" | "dark";

/** Chart colors for the active theme (validated reference palette). */
export interface ChartColors {
  series: [string, string, string];
  grid: string;
  axis: string;
  text2: string;
  surface: string;
}

const chartColors: Record<Theme, ChartColors> = {
  light: { series: ["#257de0", "#f47230", "#00b894"], grid: "#e7e7e7", axis: "#c2c2c2", text2: "#666666", surface: "#ffffff" },
  dark: { series: ["#338ced", "#e76624", "#00a888"], grid: "#303030", axis: "#474747", text2: "#9c9c9c", surface: "#191919" },
};

export interface Draft {
  id: string;
  description: string;
}

export interface Profile {
  name: string;
  email: string;
  role: "Owner" | "Admin" | "Editor" | "Viewer";
  timezone: string;
}

export interface Session {
  id: string;
  device: string;
  location: string;
  lastActive: string;
  current: boolean;
}

const initialProfile: Profile = { name: "Admin User", email: "admin@acme.test", role: "Admin", timezone: "Asia/Dhaka" };

const initialSessions: Session[] = [
  { id: "s1", device: "Chrome on Windows", location: "Dhaka, BD · 192.168.10.24", lastActive: "Active now", current: true },
  { id: "s2", device: "Firefox on Ubuntu", location: "Dhaka, BD · 192.168.10.31", lastActive: "2 hours ago", current: false },
  { id: "s3", device: "Safari on iPhone", location: "Chattogram, BD · 103.4.145.9", lastActive: "3 days ago", current: false },
];

export const initialsOf = (name: string) =>
  name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]!.toUpperCase())
    .join("") || "?";

interface AppState {
  theme: Theme;
  toggleTheme: () => void;
  colors: ChartColors;
  org: string;
  setOrg: (org: string) => void;
  routes: Route[];
  saveRoute: (route: Route, isNew: boolean) => void;
  toggleRoute: (id: string) => void;
  keys: ApiKey[];
  addKey: (key: ApiKey) => void;
  revokeKey: (id: string) => void;
  drafts: Draft[];
  versions: ConfigVersion[];
  replicas: Replica[];
  publish: () => void;
  rollback: (version: number) => void;
  /** Shows a toastr-style notification. Defaults to a success toast. */
  showToast: (message: string, type?: ToastType) => void;
  accessToken: string | null;
  accessTokenDeadline: number | null;
  authenticatedUser: AuthenticatedUser | null;
  previewMode: boolean;
  sessionExpired: boolean;
  storeAccessToken: (token: string, expiresInSeconds: number) => void;
  setAuthenticatedUser: (user: AuthenticatedUser) => void;
  enterPreviewMode: () => void;
  clearSession: () => void;
  expireSession: () => void;
  clearSessionExpired: () => void;
  profile: Profile;
  updateProfile: (profile: Profile) => void;
  sessions: Session[];
  endSession: (id: string) => void;
  endOtherSessions: () => void;
}

export type ToastType = "success" | "info" | "warning" | "error";

const AppContext = createContext<AppState | null>(null);

function readStoredTheme(): Theme {
  try {
    const stored = localStorage.getItem("nexusgate-theme");
    if (stored === "light" || stored === "dark") return stored;
  } catch {
    // Storage can be unavailable (private mode, blocked site data).
  }
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

export function AppProvider({ children }: { children: ReactNode }) {
  const [theme, setTheme] = useState<Theme>(readStoredTheme);
  const [org, setOrg] = useState("Acme Corp");
  const [routes, setRoutes] = useState(initialRoutes);
  const [keys, setKeys] = useState(initialKeys);
  const [drafts, setDrafts] = useState<Draft[]>([]);
  const [versions, setVersions] = useState(initialVersions);
  const [replicas, setReplicas] = useState(initialReplicas);
  const [profile, setProfile] = useState(initialProfile);
  const [sessions, setSessions] = useState(initialSessions);
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [accessTokenDeadline, setAccessTokenDeadline] = useState<number | null>(null);
  const [authenticatedUser, setAuthenticatedUserState] = useState<AuthenticatedUser | null>(null);
  const [previewMode, setPreviewMode] = useState(false);
  const [sessionExpired, setSessionExpired] = useState(false);

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem("nexusgate-theme", theme);
    } catch {
      // Ignore: the theme still applies for this session.
    }
  }, [theme]);

  const showToast = useCallback((message: string, type: ToastType = "success") => {
    toast[type](message);
  }, []);

  const storeAccessToken = useCallback((token: string, expiresInSeconds: number) => {
    setAccessToken(token);
    setAccessTokenDeadline(Date.now() + expiresInSeconds * 1000);
    setPreviewMode(false);
    setSessionExpired(false);
  }, []);

  const enterPreviewMode = useCallback(() => setPreviewMode(true), []);

  const clearSession = useCallback(() => {
    setAccessToken(null);
    setAccessTokenDeadline(null);
    setAuthenticatedUserState(null);
    setPreviewMode(false);
    setSessionExpired(false);
  }, []);

  const expireSession = useCallback(() => {
    setAccessToken(null);
    setAccessTokenDeadline(null);
    setAuthenticatedUserState(null);
    setPreviewMode(false);
    setSessionExpired(true);
  }, []);

  const clearSessionExpired = useCallback(() => setSessionExpired(false), []);

  useEffect(() => {
    if (!accessToken || accessTokenDeadline === null) return;

    const delay = accessTokenDeadline - Date.now();
    if (!Number.isFinite(delay) || delay <= 0) {
      expireSession();
      return;
    }

    // setTimeout fires at once for delays above 2^31-1 ms (about 24.8 days); clamp long TTLs.
    const timerId = window.setTimeout(expireSession, Math.min(delay, 2_147_483_647));
    return () => window.clearTimeout(timerId);
  }, [accessToken, accessTokenDeadline, expireSession]);

  const addDraft = useCallback((description: string) => {
    setDrafts((d) => [...d, { id: crypto.randomUUID(), description }]);
  }, []);

  const saveRoute = useCallback(
    (route: Route, isNew: boolean) => {
      setRoutes((rs) => (isNew ? [...rs, route] : rs.map((r) => (r.id === route.id ? route : r))));
      addDraft(`${isNew ? "Create" : "Update"} route ${route.methods.join(",")} ${route.host}${route.path}`);
    },
    [addDraft],
  );

  const toggleRoute = useCallback(
    (id: string) => {
      setRoutes((rs) => rs.map((r) => (r.id === id ? { ...r, enabled: !r.enabled } : r)));
      const route = routes.find((r) => r.id === id);
      if (route) addDraft(`${route.enabled ? "Disable" : "Enable"} route ${route.host}${route.path}`);
    },
    [routes, addDraft],
  );

  const releaseVersion = useCallback(
    (summary: string) => {
      const next = versions[0].version + 1;
      const hex = () => Math.random().toString(16).slice(2, 6);
      setVersions((vs) => [
        { version: next, checksum: `sha256:${hex()}…${hex()}`, publishedBy: "you", publishedAt: "Just now", summary },
        ...vs,
      ]);
      // Replicas pick up the new snapshot one after another, as they would over NATS.
      initialReplicas.forEach((replica, i) => {
        window.setTimeout(() => {
          setReplicas((rs) => rs.map((r) => (r.id === replica.id ? { ...r, configVersion: next } : r)));
        }, 1200 + i * 1100);
      });
      return next;
    },
    [versions],
  );

  const publish = useCallback(() => {
    if (drafts.length === 0) return;
    const summary = drafts.length === 1 ? drafts[0].description : `${drafts.length} changes: ${drafts.map((d) => d.description).join("; ")}`;
    const next = releaseVersion(summary);
    setDrafts([]);
    showToast(`Published config v${next}. Replicas are syncing.`);
  }, [drafts, releaseVersion, showToast]);

  const rollback = useCallback(
    (version: number) => {
      const next = releaseVersion(`Roll back to v${version}`);
      showToast(`Published v${next} with the contents of v${version}.`);
    },
    [releaseVersion, showToast],
  );

  const value = useMemo<AppState>(
    () => ({
      theme,
      toggleTheme: () => setTheme((t) => (t === "light" ? "dark" : "light")),
      colors: chartColors[theme],
      org,
      setOrg,
      routes,
      saveRoute,
      toggleRoute,
      keys,
      addKey: (key) => setKeys((ks) => [key, ...ks]),
      revokeKey: (id) => setKeys((ks) => ks.map((k) => (k.id === id ? { ...k, status: "revoked" } : k))),
      drafts,
      versions,
      replicas,
      publish,
      rollback,
      showToast,
      accessToken,
      accessTokenDeadline,
      authenticatedUser,
      previewMode,
      sessionExpired,
      storeAccessToken,
      setAuthenticatedUser: setAuthenticatedUserState,
      enterPreviewMode,
      clearSession,
      expireSession,
      clearSessionExpired,
      profile,
      updateProfile: setProfile,
      sessions,
      endSession: (id) => setSessions((ss) => ss.filter((s) => s.id !== id || s.current)),
      endOtherSessions: () => setSessions((ss) => ss.filter((s) => s.current)),
    }),
    [
      theme,
      org,
      routes,
      saveRoute,
      toggleRoute,
      keys,
      drafts,
      versions,
      replicas,
      publish,
      rollback,
      showToast,
      accessToken,
      accessTokenDeadline,
      authenticatedUser,
      previewMode,
      sessionExpired,
      storeAccessToken,
      enterPreviewMode,
      clearSession,
      expireSession,
      clearSessionExpired,
      profile,
      sessions,
    ],
  );

  return (
    <AppContext.Provider value={value}>
      {children}
      {/* Mounted here, not in Layout, so toasts also show on the login page (for example after signing out). */}
      <ToastContainer position="top-right" autoClose={4000} newestOnTop closeOnClick pauseOnHover pauseOnFocusLoss theme="colored" limit={4} />
    </AppContext.Provider>
  );
}

export function useApp() {
  const ctx = useContext(AppContext);
  if (!ctx) throw new Error("useApp must be used inside AppProvider");
  return ctx;
}
