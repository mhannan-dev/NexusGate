import { useEffect, useRef, useState } from "react";
import { Link, useNavigate } from "react-router";
import { ChevronDown, LockKeyhole, LogOut, UserRound } from "lucide-react";
import { initialsOf, useApp } from "../state/app";

export function Avatar({ name, size = "sm" }: { name: string; size?: "sm" | "lg" }) {
  return (
    <span
      className={
        size === "lg"
          ? "grid size-16 shrink-0 place-items-center rounded-full bg-accent-soft text-xl font-semibold text-accent-soft-fg"
          : "grid size-8 shrink-0 place-items-center rounded-full bg-accent-soft text-xs font-semibold text-accent-soft-fg"
      }
      aria-hidden
    >
      {initialsOf(name)}
    </span>
  );
}

const itemClass = "flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-left text-sm text-fg hover:bg-subtle focus:bg-subtle focus:outline-none";

export function UserMenu() {
  const { profile, authenticatedUser, org, showToast, clearSession } = useApp();
  const navigate = useNavigate();
  const name = authenticatedUser?.name ?? profile.name;
  const email = authenticatedUser?.email ?? profile.email;
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    menuRef.current?.querySelector<HTMLElement>("[role=menuitem]")?.focus();
    const onPointer = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen(false);
        buttonRef.current?.focus();
      }
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        const items = [...(menuRef.current?.querySelectorAll<HTMLElement>("[role=menuitem]") ?? [])];
        const index = items.indexOf(document.activeElement as HTMLElement);
        const next = e.key === "ArrowDown" ? (index + 1) % items.length : (index - 1 + items.length) % items.length;
        items[next]?.focus();
      }
    };
    document.addEventListener("pointerdown", onPointer);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("pointerdown", onPointer);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const signOut = () => {
    setOpen(false);
    clearSession();
    navigate("/login");
    showToast("You have signed out. Sign in again to continue.", "info");
  };

  return (
    <div ref={rootRef} className="relative ml-1">
      <button
        ref={buttonRef}
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label={`Account menu for ${name}`}
        className="flex items-center gap-1 rounded-full p-0.5 pr-1.5 hover:bg-subtle"
      >
        <Avatar name={name} />
        <ChevronDown size={14} className="text-muted" aria-hidden />
      </button>

      {open && (
        <div ref={menuRef} role="menu" aria-label="Account" className="absolute right-0 z-50 mt-2 w-64 rounded-xl border border-line bg-surface p-1.5 shadow-lg">
          <div className="flex items-center gap-3 px-2.5 py-2.5">
            <Avatar name={name} />
            <div className="min-w-0">
              <p className="truncate text-sm font-semibold text-fg">{name}</p>
              <p className="truncate text-xs text-muted">{email}</p>
              <p className="mt-0.5 text-xs text-muted">
                {authenticatedUser ? "Signed in" : profile.role} · {org}
              </p>
            </div>
          </div>
          <div className="my-1 border-t border-line" />
          <Link role="menuitem" to="/account/profile" className={itemClass} onClick={() => setOpen(false)}>
            <UserRound size={16} className="text-muted" aria-hidden />
            Profile
          </Link>
          <Link role="menuitem" to="/account/security" className={itemClass} onClick={() => setOpen(false)}>
            <LockKeyhole size={16} className="text-muted" aria-hidden />
            Password & security
          </Link>
          <div className="my-1 border-t border-line" />
          <button role="menuitem" type="button" className={itemClass} onClick={signOut}>
            <LogOut size={16} className="text-muted" aria-hidden />
            Sign out
          </button>
        </div>
      )}
    </div>
  );
}
