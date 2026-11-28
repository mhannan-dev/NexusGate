import { useMemo, useState } from "react";
import { Pencil, Plus, Search } from "lucide-react";
import { policies, services, type HttpMethod, type Route } from "../data/mock";
import { useApp } from "../state/app";
import { Badge, Button, Card, Checkbox, Drawer, Field, Input, MethodBadge, PageHeader, Select, TableWrap, Toggle, cx, td, th } from "../components/ui";

const METHODS: HttpMethod[] = ["GET", "POST", "PUT", "PATCH", "DELETE"];

const emptyRoute = (): Route => ({
  id: "",
  host: "api.acme.test",
  path: "/",
  methods: ["GET"],
  service: services[0].name,
  priority: 100,
  policies: [],
  enabled: true,
  rps: 0,
  p99: 0,
  errorRate: 0,
});

function RouteForm({ initial, onClose }: { initial: Route | null; onClose: () => void }) {
  const { routes, saveRoute, showToast } = useApp();
  const isNew = initial === null;
  const [form, setForm] = useState<Route>(initial ?? emptyRoute());
  const [submitted, setSubmitted] = useState(false);

  const set = <K extends keyof Route>(key: K, value: Route[K]) => setForm((f) => ({ ...f, [key]: value }));

  const pathError = !form.path.startsWith("/") ? "Path must start with /" : /\/\.\.?(\/|$)/.test(form.path) ? "Path cannot contain . or .. segments" : undefined;
  const hostError = !/^[a-z0-9.-]+$/i.test(form.host) ? "Enter a hostname such as api.example.com" : undefined;
  const methodError = form.methods.length === 0 ? "Choose at least one method" : undefined;
  const conflict = routes.find(
    (r) => r.id !== form.id && r.host === form.host && r.path === form.path && r.methods.some((m) => form.methods.includes(m)),
  );
  const conflictError = conflict ? `Ambiguous: ${conflict.id} already matches ${conflict.host}${conflict.path} for ${conflict.methods.filter((m) => form.methods.includes(m)).join(", ")}` : undefined;
  const valid = !pathError && !hostError && !methodError && !conflictError;

  const submit = () => {
    setSubmitted(true);
    if (!valid) {
      showToast(conflictError ?? "Fix the highlighted fields before saving.", "error");
      return;
    }
    const id = form.id || `rt_${String(routes.length + 1).padStart(2, "0")}`;
    saveRoute({ ...form, id }, isNew);
    showToast(`${isNew ? "Created" : "Updated"} ${id} as a draft. Publish the configuration to apply it.`, "info");
    onClose();
  };

  return (
    <Drawer
      open
      title={isNew ? "New route" : `Edit ${form.id}`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={submit}>
            {isNew ? "Create draft" : "Save draft"}
          </Button>
        </>
      }
    >
      <Field label="Host" error={submitted ? hostError : undefined} hint="Requests are matched on the Host header.">
        <Input value={form.host} onChange={(e) => set("host", e.target.value.trim())} />
      </Field>
      <Field label="Path" error={submitted ? pathError : undefined} hint="Use {name} for a path parameter, for example /orders/{id}.">
        <Input value={form.path} onChange={(e) => set("path", e.target.value.trim())} className="font-mono" />
      </Field>
      <fieldset>
        <legend className="mb-1.5 text-sm font-medium text-fg">Methods</legend>
        <div className="flex flex-wrap gap-x-4 gap-y-2">
          {METHODS.map((m) => (
            <Checkbox
              key={m}
              label={<span className="font-mono text-xs">{m}</span>}
              checked={form.methods.includes(m)}
              onChange={(on) => set("methods", on ? [...form.methods, m] : form.methods.filter((x) => x !== m))}
            />
          ))}
        </div>
        {submitted && methodError && <p className="mt-1 text-xs text-critical-text">{methodError}</p>}
      </fieldset>
      {submitted && conflictError && (
        <p className="rounded-lg border border-critical/40 bg-critical/10 px-3 py-2 text-sm text-critical-text" role="alert">
          {conflictError}
        </p>
      )}
      <div className="grid grid-cols-2 gap-4">
        <Field label="Service">
          <Select value={form.service} onChange={(e) => set("service", e.target.value)}>
            {services.map((s) => (
              <option key={s.id}>{s.name}</option>
            ))}
          </Select>
        </Field>
        <Field label="Priority" hint="Higher wins.">
          <Input type="number" min={0} max={1000} value={form.priority} onChange={(e) => set("priority", Number(e.target.value))} />
        </Field>
      </div>
      <fieldset>
        <legend className="mb-1.5 text-sm font-medium text-fg">Policies</legend>
        <p className="mb-2 text-xs text-muted">Applied in order: authentication, then rate limits, then caching.</p>
        <div className="space-y-2">
          {policies.map((p) => (
            <Checkbox
              key={p.id}
              label={p.name}
              checked={form.policies.includes(p.id)}
              onChange={(on) => set("policies", on ? [...form.policies, p.id] : form.policies.filter((x) => x !== p.id))}
            />
          ))}
        </div>
      </fieldset>
    </Drawer>
  );
}

export function Routes() {
  const { routes, toggleRoute } = useApp();
  const [query, setQuery] = useState("");
  const [method, setMethod] = useState("all");
  const [status, setStatus] = useState("all");
  const [editing, setEditing] = useState<Route | null | undefined>(undefined);

  const filtered = useMemo(
    () =>
      routes.filter((r) => {
        const text = `${r.host}${r.path} ${r.service} ${r.id}`.toLowerCase();
        return (
          text.includes(query.toLowerCase()) &&
          (method === "all" || r.methods.includes(method as HttpMethod)) &&
          (status === "all" || (status === "enabled") === r.enabled)
        );
      }),
    [routes, query, method, status],
  );

  const policyName = (id: string) => policies.find((p) => p.id === id)?.name ?? id;

  return (
    <>
      <PageHeader
        title="Routes"
        description="Match incoming requests by host, path and method, and send them to a service."
        actions={
          <Button variant="primary" icon={<Plus size={16} />} onClick={() => setEditing(null)}>
            New route
          </Button>
        }
      />

      <div className="mb-4 flex flex-col gap-2 sm:flex-row">
        <label className="relative flex-1">
          <span className="sr-only">Search routes</span>
          <Search size={16} className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted" aria-hidden />
          <Input placeholder="Search by host, path, service or ID" value={query} onChange={(e) => setQuery(e.target.value)} className="pl-9" />
        </label>
        <Select value={method} onChange={(e) => setMethod(e.target.value)} className="sm:w-40" aria-label="Filter by method">
          <option value="all">All methods</option>
          {METHODS.map((m) => (
            <option key={m}>{m}</option>
          ))}
        </Select>
        <Select value={status} onChange={(e) => setStatus(e.target.value)} className="sm:w-40" aria-label="Filter by status">
          <option value="all">All statuses</option>
          <option value="enabled">Enabled</option>
          <option value="disabled">Disabled</option>
        </Select>
      </div>

      <Card>
        <TableWrap>
          <table className="w-full">
            <thead className="border-b border-line">
              <tr>
                <th className={th}>Route</th>
                <th className={th}>Service</th>
                <th className={th}>Policies</th>
                <th className={cx(th, "text-right")}>Priority</th>
                <th className={cx(th, "text-right")}>Req/s</th>
                <th className={cx(th, "text-right")}>p99</th>
                <th className={th}>Enabled</th>
                <th className={th}>
                  <span className="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {filtered.map((r) => (
                <tr key={r.id} className={cx(!r.enabled && "opacity-60")}>
                  <td className={td}>
                    <div className="flex flex-wrap gap-1">
                      {r.methods.map((m) => (
                        <MethodBadge key={m} method={m} />
                      ))}
                    </div>
                    <div className="mt-1 font-mono text-[13px]">
                      <span className="text-muted">{r.host}</span>
                      {r.path}
                    </div>
                    <div className="mt-0.5 font-mono text-[11px] text-muted">{r.id}</div>
                  </td>
                  <td className={td}>{r.service}</td>
                  <td className={td}>
                    <div className="flex max-w-xs flex-wrap gap-1">
                      {r.policies.length ? r.policies.map((p) => <Badge key={p}>{policyName(p)}</Badge>) : <span className="text-xs text-muted">None</span>}
                    </div>
                  </td>
                  <td className={cx(td, "tabular text-right")}>{r.priority}</td>
                  <td className={cx(td, "tabular text-right")}>{r.enabled ? r.rps : "—"}</td>
                  <td className={cx(td, "tabular text-right")}>{r.enabled && r.p99 ? `${r.p99.toFixed(1)} ms` : "—"}</td>
                  <td className={td}>
                    <Toggle checked={r.enabled} onChange={() => toggleRoute(r.id)} label={`${r.enabled ? "Disable" : "Enable"} ${r.id}`} />
                  </td>
                  <td className={cx(td, "text-right")}>
                    <Button variant="ghost" className="px-2" aria-label={`Edit ${r.id}`} onClick={() => setEditing(r)} icon={<Pencil size={16} />} />
                  </td>
                </tr>
              ))}
              {filtered.length === 0 && (
                <tr>
                  <td colSpan={8} className="px-5 py-12 text-center text-sm text-muted">
                    No routes match these filters.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </TableWrap>
      </Card>

      {editing !== undefined && <RouteForm initial={editing} onClose={() => setEditing(undefined)} />}
    </>
  );
}
