import { useEffect, type ButtonHTMLAttributes, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes } from "react";
import { AlertTriangle, CheckCircle2, CircleDashed, MinusCircle, X, XCircle } from "lucide-react";
import type { HttpMethod } from "../data/mock";

const cx = (...parts: (string | false | null | undefined)[]) => parts.filter(Boolean).join(" ");
export { cx };

export function Card({ children, className }: { children: ReactNode; className?: string }) {
  // min-w-0 lets a card shrink inside grid and flex parents, so wide tables scroll inside the card instead of widening the page.
  return <section className={cx("min-w-0 rounded-xl border border-line bg-surface", className)}>{children}</section>;
}

export function CardHeader({ title, subtitle, action }: { title: string; subtitle?: string; action?: ReactNode }) {
  return (
    <div className="flex items-start justify-between gap-3 px-5 pt-4 pb-3">
      <div className="min-w-0">
        <h2 className="text-sm font-semibold text-fg">{title}</h2>
        {subtitle && <p className="mt-0.5 text-xs text-muted">{subtitle}</p>}
      </div>
      {action}
    </div>
  );
}

export function PageHeader({ title, description, actions }: { title: string; description: string; actions?: ReactNode }) {
  return (
    <div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-fg">{title}</h1>
        <p className="mt-1 text-sm text-muted">{description}</p>
      </div>
      {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
    </div>
  );
}

type ButtonVariant = "primary" | "secondary" | "ghost" | "danger" | "danger-ghost";

export function Button({
  variant = "secondary",
  icon,
  children,
  className,
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: ButtonVariant; icon?: ReactNode }) {
  const styles: Record<ButtonVariant, string> = {
    primary: "bg-accent text-accent-fg hover:bg-accent-hover border-transparent",
    secondary: "bg-surface text-fg border-line hover:bg-subtle",
    ghost: "bg-transparent text-muted border-transparent hover:bg-subtle hover:text-fg",
    danger: "bg-critical text-white border-transparent hover:opacity-90",
    "danger-ghost": "bg-transparent text-critical-text border-transparent hover:bg-critical/10",
  };
  return (
    <button
      type="button"
      className={cx(
        "inline-flex h-9 items-center justify-center gap-2 rounded-lg border px-3 text-sm font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-50",
        styles[variant],
        className,
      )}
      {...props}
    >
      {icon}
      {children}
    </button>
  );
}

export function Badge({ children, tone = "neutral" }: { children: ReactNode; tone?: "neutral" | "accent" }) {
  return (
    <span
      className={cx(
        "inline-flex items-center rounded-md px-1.5 py-0.5 text-xs font-medium",
        tone === "accent" ? "bg-accent-soft text-accent-soft-fg" : "bg-subtle text-muted",
      )}
    >
      {children}
    </span>
  );
}

export function MethodBadge({ method }: { method: HttpMethod }) {
  return <span className="inline-flex rounded border border-line px-1.5 py-px font-mono text-[11px] font-semibold text-fg">{method}</span>;
}

export type StatusTone = "good" | "warning" | "critical" | "neutral";

/** Status always pairs an icon and a label with the color, never color alone. */
export function StatusPill({ tone, label }: { tone: StatusTone; label: string }) {
  const icon = {
    good: <CheckCircle2 size={14} className="text-good" aria-hidden />,
    warning: <AlertTriangle size={14} className="text-warning" aria-hidden />,
    critical: <XCircle size={14} className="text-critical" aria-hidden />,
    neutral: <MinusCircle size={14} className="text-muted" aria-hidden />,
  }[tone];
  return (
    <span className="inline-flex items-center gap-1.5 whitespace-nowrap text-xs font-medium text-fg">
      {icon}
      {label}
    </span>
  );
}

export function SyncingPill({ label }: { label: string }) {
  return (
    <span className="inline-flex items-center gap-1.5 whitespace-nowrap text-xs font-medium text-fg">
      <CircleDashed size={14} className="animate-spin text-accent" aria-hidden />
      {label}
    </span>
  );
}

export function Field({ label, hint, error, children }: { label: string; hint?: string; error?: string; children: ReactNode }) {
  return (
    <label className="block">
      <span className="mb-1.5 block text-sm font-medium text-fg">{label}</span>
      {children}
      {error ? (
        <span className="mt-1 block text-xs text-critical-text">{error}</span>
      ) : (
        hint && <span className="mt-1 block text-xs text-muted">{hint}</span>
      )}
    </label>
  );
}

const controlClass =
  "h-9 w-full rounded-lg border border-line bg-surface px-3 text-sm text-fg placeholder:text-muted focus:border-accent focus:outline-none";

export function Input(props: InputHTMLAttributes<HTMLInputElement>) {
  return <input {...props} className={cx(controlClass, props.className)} />;
}

export function Select({ children, ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select {...props} className={cx(controlClass, "pr-8", props.className)}>
      {children}
    </select>
  );
}

export function Checkbox({ label, checked, onChange }: { label: ReactNode; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <label className="flex cursor-pointer items-center gap-2 text-sm text-fg">
      <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} className="size-4 accent-[var(--accent)]" />
      {label}
    </label>
  );
}

export function Toggle({ checked, onChange, label }: { checked: boolean; onChange: () => void; label: string }) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      onClick={onChange}
      className={cx("relative inline-flex h-5 w-9 shrink-0 rounded-full transition-colors", checked ? "bg-accent" : "bg-line")}
    >
      <span className={cx("absolute top-0.5 size-4 rounded-full bg-white shadow transition-transform", checked ? "translate-x-4.5" : "translate-x-0.5")} />
    </button>
  );
}

function useEscape(open: boolean, onClose: () => void) {
  useEffect(() => {
    if (!open) return;
    const handler = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [open, onClose]);
}

export function Drawer({ open, title, onClose, children, footer }: { open: boolean; title: string; onClose: () => void; children: ReactNode; footer: ReactNode }) {
  useEscape(open, onClose);
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 flex justify-end" role="dialog" aria-modal="true" aria-label={title}>
      <div className="absolute inset-0 bg-overlay" onClick={onClose} />
      <div className="relative flex h-full w-full max-w-md flex-col border-l border-line bg-surface shadow-xl">
        <div className="flex items-center justify-between border-b border-line px-5 py-4">
          <h2 className="text-base font-semibold text-fg">{title}</h2>
          <Button variant="ghost" onClick={onClose} aria-label="Close" className="px-2" icon={<X size={18} />} />
        </div>
        <div className="flex-1 space-y-5 overflow-y-auto px-5 py-5">{children}</div>
        <div className="flex justify-end gap-2 border-t border-line px-5 py-4">{footer}</div>
      </div>
    </div>
  );
}

export function Modal({ open, title, onClose, children, footer }: { open: boolean; title: string; onClose: () => void; children: ReactNode; footer: ReactNode }) {
  useEscape(open, onClose);
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4" role="dialog" aria-modal="true" aria-label={title}>
      <div className="absolute inset-0 bg-overlay" onClick={onClose} />
      <div className="relative w-full max-w-lg rounded-xl border border-line bg-surface shadow-xl">
        <div className="flex items-center justify-between px-5 pt-5">
          <h2 className="text-base font-semibold text-fg">{title}</h2>
          <Button variant="ghost" onClick={onClose} aria-label="Close" className="px-2" icon={<X size={18} />} />
        </div>
        <div className="space-y-4 px-5 py-4">{children}</div>
        <div className="flex justify-end gap-2 px-5 pb-5">{footer}</div>
      </div>
    </div>
  );
}

export function TableWrap({ children }: { children: ReactNode }) {
  // relative keeps absolutely positioned children (such as sr-only header text) inside the scroll area.
  return <div className="relative overflow-x-auto">{children}</div>;
}

export const th = "px-5 py-2.5 text-left text-xs font-medium whitespace-nowrap text-muted";
export const td = "px-5 py-3 text-sm text-fg whitespace-nowrap";

export function healthTone(health: "healthy" | "degraded" | "unhealthy"): StatusTone {
  return health === "healthy" ? "good" : health === "degraded" ? "warning" : "critical";
}
