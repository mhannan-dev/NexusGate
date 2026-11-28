import { useState } from "react";
import { Link } from "react-router";
import { recentErrors, statusBreakdown, traffic } from "../data/mock";
import { useApp } from "../state/app";
import { LatencyChart, RequestsChart, StatTile, StatusBreakdown } from "../components/charts";
import { Card, CardHeader, MethodBadge, PageHeader, StatusPill, SyncingPill, TableWrap, cx, healthTone, td, th } from "../components/ui";

const ranges = [
  { key: 15, label: "15 min" },
  { key: 30, label: "30 min" },
  { key: 60, label: "1 hour" },
];

export function Overview() {
  const { replicas, versions, routes } = useApp();
  const [range, setRange] = useState(60);
  const data = traffic.slice(-range);
  const latest = versions[0].version;
  const topRoutes = [...routes].filter((r) => r.enabled).sort((a, b) => b.rps - a.rps).slice(0, 5);

  return (
    <>
      <PageHeader
        title="Overview"
        description="Traffic through all gateway replicas"
        actions={
          <div className="inline-flex rounded-lg border border-line bg-surface p-0.5" role="group" aria-label="Time range">
            {ranges.map((r) => (
              <button
                key={r.key}
                type="button"
                onClick={() => setRange(r.key)}
                aria-pressed={range === r.key}
                className={cx(
                  "rounded-md px-3 py-1.5 text-sm font-medium",
                  range === r.key ? "bg-subtle text-fg" : "text-muted hover:text-fg",
                )}
              >
                {r.label}
              </button>
            ))}
          </div>
        }
      />

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatTile label="Requests per minute" value="21.4K" delta="+8.2%" deltaGood context="vs previous hour" />
        <StatTile label="Added latency (p99)" value="3.8 ms" delta="−0.4 ms" deltaGood context="vs previous hour" />
        <StatTile label="Server error rate (5xx)" value="0.24%" delta="+0.05 pp" deltaGood={false} context="vs previous hour" />
        <StatTile label="Active routes" value={String(routes.filter((r) => r.enabled).length)} context={`${routes.length} configured`} />
      </div>

      <div className="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-3">
        <Card className="xl:col-span-2">
          <CardHeader title="Requests per minute" subtitle={`All routes · last ${ranges.find((r) => r.key === range)?.label}`} />
          <div className="px-3 pb-4">
            <RequestsChart data={data} />
          </div>
        </Card>

        <Card>
          <CardHeader title="Gateway replicas" subtitle={`Latest configuration: v${latest}`} />
          <ul className="divide-y divide-line">
            {replicas.map((r) => (
              <li key={r.id} className="px-5 py-3">
                <div className="flex items-center justify-between gap-2">
                  <span className="font-mono text-sm font-medium text-fg">{r.id}</span>
                  <StatusPill tone={healthTone(r.health)} label={r.health === "healthy" ? "Healthy" : r.health} />
                </div>
                <div className="mt-1.5 flex items-center justify-between gap-2 text-xs text-muted">
                  <span className="font-mono">{r.address}</span>
                  {r.configVersion === latest ? <span>config v{r.configVersion}</span> : <SyncingPill label={`v${r.configVersion} → v${latest}`} />}
                </div>
                <div className="mt-1 flex justify-between text-xs text-muted">
                  <span>Up {r.uptime}</span>
                  <span className="tabular">{r.rps} req/s</span>
                </div>
              </li>
            ))}
          </ul>
        </Card>

        <Card className="xl:col-span-2">
          <CardHeader title="Gateway added latency" subtitle="Time spent inside the gateway, excluding the upstream" />
          <div className="px-3 pb-4">
            <LatencyChart data={data} />
          </div>
        </Card>

        <Card>
          <CardHeader title="Responses by status class" subtitle="Last hour · 1.27M requests" />
          <div className="px-5 pb-5">
            <StatusBreakdown parts={statusBreakdown} />
          </div>
        </Card>

        <Card className="xl:col-span-2">
          <CardHeader title="Busiest routes" action={<Link to="/routes" className="text-sm font-medium text-accent-soft-fg hover:underline">All routes</Link>} />
          <TableWrap>
            <table className="w-full">
              <thead className="border-y border-line bg-subtle/50">
                <tr>
                  <th className={th}>Route</th>
                  <th className={th}>Service</th>
                  <th className={cx(th, "text-right")}>Req/s</th>
                  <th className={cx(th, "text-right")}>p99</th>
                  <th className={cx(th, "text-right")}>Errors</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-line">
                {topRoutes.map((r) => (
                  <tr key={r.id}>
                    <td className={td}>
                      <span className="flex items-center gap-2">
                        <MethodBadge method={r.methods[0]} />
                        {r.methods.length > 1 && <span className="text-xs text-muted">+{r.methods.length - 1}</span>}
                        <span className="font-mono text-[13px]">{r.path}</span>
                      </span>
                    </td>
                    <td className={cx(td, "text-muted")}>{r.service}</td>
                    <td className={cx(td, "tabular text-right")}>{r.rps}</td>
                    <td className={cx(td, "tabular text-right")}>{r.p99.toFixed(1)} ms</td>
                    <td className={cx(td, "tabular text-right", r.errorRate >= 1 && "font-semibold text-critical-text")}>{r.errorRate.toFixed(2)}%</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableWrap>
        </Card>

        <Card>
          <CardHeader title="Recent errors" subtitle="Credentials and bodies are never logged" />
          <ul className="divide-y divide-line">
            {recentErrors.map((e) => (
              <li key={e.traceId} className="px-5 py-3">
                <div className="flex items-center justify-between gap-2 text-xs">
                  <span className="font-mono font-medium text-fg">{e.route}</span>
                  <StatusPill tone={e.status === 429 ? "warning" : "critical"} label={String(e.status)} />
                </div>
                <p className="mt-1 text-xs text-muted">{e.message}</p>
                <p className="mt-1 font-mono text-[11px] text-muted">
                  {e.time} · trace {e.traceId}
                </p>
              </li>
            ))}
          </ul>
        </Card>
      </div>
    </>
  );
}
