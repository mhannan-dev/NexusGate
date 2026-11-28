import { useState } from "react";
import { NavLink, Outlet, useLocation } from "react-router";
import {
  Building2,
  GitBranch,
  KeyRound,
  LayoutDashboard,
  Menu,
  Moon,
  Network,
  ScrollText,
  Server,
  ShieldCheck,
  Sun,
  X,
} from "lucide-react";
import { organizations } from "../data/mock";
import { useApp } from "../state/app";
import { Button, cx } from "./ui";
import { UserMenu } from "./UserMenu";

const nav = [
  { to: "/dashboard", label: "Overview", icon: LayoutDashboard, end: true },
  { to: "/routes", label: "Routes", icon: Network },
  { to: "/services", label: "Services", icon: Server },
  { to: "/api-keys", label: "API keys", icon: KeyRound },
  { to: "/policies", label: "Policies", icon: ShieldCheck },
  { to: "/config", label: "Configuration", icon: GitBranch },
  { to: "/audit", label: "Audit log", icon: ScrollText },
];

function Logo({ compact = false }: { compact?: boolean }) {
  return (
    <div className="flex items-center gap-2.5">
      <svg width="28" height="28" viewBox="0 0 28 28" aria-hidden={!compact} aria-label={compact ? "NexusGate" : undefined}>
        <rect width="28" height="28" rx="7" fill="var(--accent)" />
        <path d="M8 19V9l6 6 6-6v10" fill="none" stroke="#fff" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
      <span className={cx("text-[15px] font-semibold tracking-tight text-fg", compact && "hidden sm:inline")}>NexusGate</span>
    </div>
  );
}

function Sidebar({ onNavigate }: { onNavigate?: () => void }) {
  const { drafts } = useApp();
  return (
    <div className="flex h-full flex-col">
      <div className="px-5 py-5">
        <Logo />
      </div>
      <nav className="flex-1 space-y-0.5 px-3" aria-label="Main">
        {nav.map(({ to, label, icon: Icon, end }) => (
          <NavLink
            key={to}
            to={to}
            end={end}
            onClick={onNavigate}
            className={({ isActive }) =>
              cx(
                "flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                isActive ? "bg-accent-soft text-accent-soft-fg" : "text-muted hover:bg-subtle hover:text-fg",
              )
            }
          >
            <Icon size={18} aria-hidden />
            <span className="flex-1">{label}</span>
            {to === "/config" && drafts.length > 0 && (
              <span className="rounded-full bg-accent px-1.5 text-[11px] font-semibold text-accent-fg">{drafts.length}</span>
            )}
          </NavLink>
        ))}
      </nav>
    </div>
  );
}

export function Layout() {
  const { theme, toggleTheme, org, setOrg, drafts, previewMode } = useApp();
  const [menuOpen, setMenuOpen] = useState(false);
  const location = useLocation();

  return (
    <div className="min-h-screen min-w-0 lg:pl-60">
      <aside className="fixed inset-y-0 left-0 hidden w-60 border-r border-line bg-surface lg:block">
        <Sidebar />
      </aside>

      {menuOpen && (
        <div className="fixed inset-0 z-40 lg:hidden" role="dialog" aria-modal="true" aria-label="Navigation">
          <div className="absolute inset-0 bg-overlay" onClick={() => setMenuOpen(false)} />
          <aside className="relative h-full w-64 border-r border-line bg-surface">
            <Button variant="ghost" className="absolute top-4 right-3 px-2" aria-label="Close menu" onClick={() => setMenuOpen(false)} icon={<X size={18} />} />
            <Sidebar onNavigate={() => setMenuOpen(false)} />
          </aside>
        </div>
      )}

      <header className="sticky top-0 z-30 flex h-14 items-center gap-3 border-b border-line bg-surface/90 px-4 backdrop-blur sm:px-6">
        <Button variant="ghost" className="px-2 lg:hidden" aria-label="Open menu" onClick={() => setMenuOpen(true)} icon={<Menu size={20} />} />
        <div className="lg:hidden">
          <Logo compact />
        </div>
        <label className="flex min-w-0 items-center gap-2">
          <Building2 size={16} className="hidden text-muted sm:block" aria-hidden />
          <span className="sr-only">Organization</span>
          <select
            value={org}
            onChange={(e) => setOrg(e.target.value)}
            className="h-8 rounded-lg border border-line bg-surface px-2 text-sm font-medium text-fg focus:outline-none"
          >
            {organizations.map((o) => (
              <option key={o}>{o}</option>
            ))}
          </select>
        </label>
        <span className="hidden items-center gap-1.5 rounded-md bg-subtle px-2 py-1 text-xs font-medium text-muted sm:inline-flex">
          <span className="size-1.5 rounded-full bg-good" aria-hidden />
          Local
        </span>
        {previewMode && (
          <span className="inline-flex items-center rounded-md border border-amber-200 bg-amber-50 px-2 py-1 text-[11px] font-medium text-amber-800">
            Preview: mock data
          </span>
        )}
        <div className="ml-auto flex items-center gap-1">
          <Button
            variant="ghost"
            className="px-2"
            onClick={toggleTheme}
            aria-label={theme === "dark" ? "Switch to light theme" : "Switch to dark theme"}
            icon={theme === "dark" ? <Sun size={18} /> : <Moon size={18} />}
          />
          <UserMenu />
        </div>
      </header>

      {drafts.length > 0 && location.pathname !== "/config" && (
        <div className="border-b border-line bg-accent-soft px-4 py-2 text-sm text-accent-soft-fg sm:px-6">
          <span className="font-medium">
            {drafts.length} unpublished {drafts.length === 1 ? "change" : "changes"}.
          </span>{" "}
          Gateways keep serving the current version until you{" "}
          <NavLink to="/config" className="font-semibold underline underline-offset-2">
            review and publish
          </NavLink>
          .
        </div>
      )}

      <main className="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:py-8">
        <Outlet />
      </main>
    </div>
  );
}
