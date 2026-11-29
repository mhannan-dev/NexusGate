import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import { NavLink } from "react-router";
import { Check, Eye, EyeOff, Info, Monitor, X } from "lucide-react";
import { useApp, type Profile } from "../state/app";
import { Avatar } from "../components/UserMenu";
import { Badge, Button, Card, CardHeader, Field, Input, PageHeader, Select, cx } from "../components/ui";

const timezones = ["Asia/Dhaka", "Asia/Kolkata", "Asia/Singapore", "Europe/London", "Europe/Berlin", "America/New_York", "America/Los_Angeles", "UTC"];

function AccountTabs() {
  const tab = ({ isActive }: { isActive: boolean }) =>
    cx("border-b-2 px-1 pb-3 text-sm font-medium", isActive ? "border-accent text-fg" : "border-transparent text-muted hover:text-fg");
  return (
    <nav className="mb-6 flex gap-6 border-b border-line" aria-label="Account sections">
      <NavLink to="/account/profile" className={tab}>
        Profile
      </NavLink>
      <NavLink to="/account/security" className={tab}>
        Password & security
      </NavLink>
    </nav>
  );
}

function AccountShell({ children }: { children: ReactNode }) {
  return (
    <>
      <PageHeader title="Account" description="Your personal details and sign-in security. These settings apply to you, not the organization." />
      <AccountTabs />
      <div className="max-w-3xl space-y-4">{children}</div>
    </>
  );
}

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function AccountProfile() {
  const { profile, authenticatedUser, updateProfile, showToast, org } = useApp();
  const currentProfile = authenticatedUser
    ? { ...profile, name: authenticatedUser.name, email: authenticatedUser.email }
    : profile;
  const isReadOnly = authenticatedUser !== null;
  const [form, setForm] = useState<Profile>(currentProfile);
  const [submitted, setSubmitted] = useState(false);

  useEffect(() => {
    setForm(currentProfile);
    setSubmitted(false);
  }, [profile, authenticatedUser]);

  const nameError = form.name.trim().length < 2 ? "Enter your full name" : undefined;
  const emailError = !emailPattern.test(form.email) ? "Enter a valid email address" : undefined;
  const dirty = !isReadOnly && JSON.stringify(form) !== JSON.stringify(profile);
  const emailChanged = !isReadOnly && form.email !== profile.email;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (isReadOnly) return;
    setSubmitted(true);
    if (nameError || emailError) {
      showToast("Fix the highlighted fields before saving.", "error");
      return;
    }
    updateProfile({ ...form, name: form.name.trim() });
    setSubmitted(false);
    showToast(emailChanged ? `Profile saved. A confirmation link was sent to ${form.email}.` : "Profile saved.");
  };

  return (
    <AccountShell>
      <Card>
        <form onSubmit={submit} noValidate>
          {isReadOnly && (
            <p className="border-b border-line bg-subtle/60 px-5 py-3 text-sm text-muted">
              Profile changes are not saved to the management API yet.
            </p>
          )}
          <div className="flex items-center gap-4 border-b border-line px-5 py-5">
            <Avatar name={form.name || profile.name} size="lg" />
            <div className="min-w-0">
              <p className="truncate text-base font-semibold text-fg">{form.name || "—"}</p>
              <p className="mt-1 flex flex-wrap items-center gap-1.5 text-sm text-muted">
                {authenticatedUser ? (
                  <Badge tone="accent">{authenticatedUser.status}</Badge>
                ) : (
                  <>
                    <Badge tone="accent">{profile.role}</Badge>
                    <span>in {org}</span>
                  </>
                )}
              </p>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-5 px-5 py-5 sm:grid-cols-2">
            <Field label="Full name" error={submitted ? nameError : undefined}>
              <Input
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                autoComplete="name"
                readOnly={isReadOnly}
                className={isReadOnly ? "cursor-not-allowed bg-subtle text-muted" : undefined}
              />
            </Field>
            <Field
              label="Email address"
              error={submitted ? emailError : undefined}
              hint={isReadOnly ? undefined : emailChanged && !emailError ? "We will send a confirmation link to the new address before switching." : "Used for sign-in and security alerts."}
            >
              <Input
                type="email"
                value={form.email}
                onChange={(e) => setForm({ ...form, email: e.target.value.trim() })}
                autoComplete="email"
                readOnly={isReadOnly}
                className={isReadOnly ? "cursor-not-allowed bg-subtle text-muted" : undefined}
              />
            </Field>
            {authenticatedUser ? (
              <Field label="Account status">
                <Input value={authenticatedUser.status} readOnly className="cursor-not-allowed bg-subtle text-muted" />
              </Field>
            ) : (
              <>
                <Field label="Role" hint="Only an organization owner can change roles.">
                  <Input value={profile.role} disabled className="cursor-not-allowed bg-subtle text-muted" />
                </Field>
                <Field label="Time zone" hint="Used for timestamps in charts and the audit log.">
                  <Select value={form.timezone} onChange={(e) => setForm({ ...form, timezone: e.target.value })}>
                    {timezones.map((tz) => (
                      <option key={tz}>{tz}</option>
                    ))}
                  </Select>
                </Field>
              </>
            )}
          </div>

          {!isReadOnly && (
            <div className="flex justify-end gap-2 border-t border-line px-5 py-4">
              <Button disabled={!dirty} onClick={() => { setForm(profile); setSubmitted(false); }}>
                Discard
              </Button>
              <Button type="submit" variant="primary" disabled={!dirty}>
                Save changes
              </Button>
            </div>
          )}
        </form>
      </Card>
    </AccountShell>
  );
}

function PasswordInput({ value, onChange, autoComplete, id }: { value: string; onChange: (v: string) => void; autoComplete: string; id?: string }) {
  const [visible, setVisible] = useState(false);
  return (
    <span className="relative block">
      <Input id={id} type={visible ? "text" : "password"} value={value} onChange={(e) => onChange(e.target.value)} autoComplete={autoComplete} className="pr-10" />
      <button
        type="button"
        onClick={() => setVisible((v) => !v)}
        aria-label={visible ? "Hide password" : "Show password"}
        className="absolute inset-y-0 right-0 grid w-10 place-items-center text-muted hover:text-fg"
      >
        {visible ? <EyeOff size={16} aria-hidden /> : <Eye size={16} aria-hidden />}
      </button>
    </span>
  );
}

function Rule({ ok, children }: { ok: boolean; children: ReactNode }) {
  return (
    <li className={cx("flex items-center gap-2 text-xs", ok ? "text-good-text" : "text-muted")}>
      {ok ? <Check size={14} aria-hidden /> : <X size={14} aria-hidden />}
      {children}
      <span className="sr-only">{ok ? "(met)" : "(not met)"}</span>
    </li>
  );
}

export function AccountSecurity() {
  const { sessions, endSession, endOtherSessions, showToast } = useApp();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [submitted, setSubmitted] = useState(false);

  const rules = {
    length: next.length >= 12,
    mixed: /[a-z]/.test(next) && /[A-Z]/.test(next),
    number: /\d/.test(next),
    different: next.length > 0 && next !== current,
  };
  const strongEnough = Object.values(rules).every(Boolean);
  const matches = next.length > 0 && next === confirm;
  const currentError = submitted && !current ? "Enter your current password" : undefined;
  const confirmError = submitted && !matches ? "Passwords do not match" : undefined;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    setSubmitted(true);
    if (!current || !strongEnough || !matches) {
      showToast(!current ? "Enter your current password." : !matches ? "The new passwords do not match." : "The new password does not meet the requirements.", "error");
      return;
    }
    setCurrent("");
    setNext("");
    setConfirm("");
    setSubmitted(false);
    endOtherSessions();
    showToast("Password changed. Your other sessions were signed out.");
  };

  const others = sessions.filter((s) => !s.current);

  return (
    <AccountShell>
      <Card>
        <CardHeader title="Change password" subtitle="Changing your password signs you out on every other device." />
        <form onSubmit={submit} noValidate className="space-y-5 border-t border-line px-5 py-5">
          <p className="flex gap-2 rounded-lg bg-subtle px-3 py-2.5 text-xs text-muted">
            <Info size={14} className="mt-px shrink-0" aria-hidden />
            If your organization signs in with single sign-on, change your password with your identity provider instead.
          </p>
          <Field label="Current password" error={currentError}>
            <PasswordInput value={current} onChange={setCurrent} autoComplete="current-password" />
          </Field>
          <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
            <Field label="New password">
              <PasswordInput value={next} onChange={setNext} autoComplete="new-password" />
            </Field>
            <Field label="Confirm new password" error={confirmError}>
              <PasswordInput value={confirm} onChange={setConfirm} autoComplete="new-password" />
            </Field>
          </div>
          <ul className="grid grid-cols-1 gap-1.5 sm:grid-cols-2" aria-label="Password requirements">
            <Rule ok={rules.length}>At least 12 characters</Rule>
            <Rule ok={rules.mixed}>Upper- and lowercase letters</Rule>
            <Rule ok={rules.number}>At least one number</Rule>
            <Rule ok={rules.different}>Different from the current password</Rule>
          </ul>
          <div className="flex justify-end">
            <Button type="submit" variant="primary" disabled={!strongEnough || !confirm}>
              Update password
            </Button>
          </div>
        </form>
      </Card>

      <Card>
        <CardHeader
          title="Active sessions"
          subtitle="Devices that are signed in to your account."
          action={
            others.length > 0 ? (
              <Button
                variant="danger-ghost"
                onClick={() => {
                  endOtherSessions();
                  showToast("Signed out of all other sessions.", "info");
                }}
              >
                Sign out others
              </Button>
            ) : undefined
          }
        />
        <ul className="divide-y divide-line border-t border-line">
          {sessions.map((s) => (
            <li key={s.id} className="flex items-center gap-3 px-5 py-3">
              <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-subtle text-muted">
                <Monitor size={17} aria-hidden />
              </span>
              <div className="min-w-0 flex-1">
                <p className="flex flex-wrap items-center gap-2 text-sm font-medium text-fg">
                  {s.device}
                  {s.current && <Badge tone="accent">This device</Badge>}
                </p>
                <p className="truncate text-xs text-muted">
                  {s.location} · {s.lastActive}
                </p>
              </div>
              {!s.current && (
                <Button
                  variant="ghost"
                  onClick={() => {
                    endSession(s.id);
                    showToast(`Signed out ${s.device}.`, "info");
                  }}
                >
                  Sign out
                </Button>
              )}
            </li>
          ))}
        </ul>
      </Card>
    </AccountShell>
  );
}
