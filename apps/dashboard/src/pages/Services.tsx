import { services } from "../data/mock";
import { useApp } from "../state/app";
import { Badge, Card, PageHeader, StatusPill, healthTone, type StatusTone } from "../components/ui";

const circuitTone: Record<string, { tone: StatusTone; label: string; help: string }> = {
  closed: { tone: "good", label: "Circuit closed", help: "Traffic flows normally." },
  "half-open": { tone: "warning", label: "Circuit half-open", help: "Sending trial requests after failures." },
  open: { tone: "critical", label: "Circuit open", help: "Requests fail fast until the cool-down ends." },
};

export function Services() {
  const { routes } = useApp();
  return (
    <>
      <PageHeader title="Services" description="Upstream groups that routes send traffic to, with health and load balancing." />
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        {services.map((s) => {
          const healthy = s.upstreams.filter((u) => u.health !== "unhealthy").length;
          const circuit = circuitTone[s.circuit];
          const routeCount = routes.filter((r) => r.service === s.name).length;
          return (
            <Card key={s.id}>
              <div className="flex flex-wrap items-start justify-between gap-3 px-5 pt-4 pb-3">
                <div>
                  <h2 className="font-mono text-base font-semibold text-fg">{s.name}</h2>
                  <p className="mt-1 flex flex-wrap gap-1.5">
                    <Badge>{s.protocol.toUpperCase()}</Badge>
                    <Badge>Round robin</Badge>
                    <Badge>
                      {routeCount} {routeCount === 1 ? "route" : "routes"}
                    </Badge>
                  </p>
                </div>
                <div className="text-right">
                  <StatusPill tone={circuit.tone} label={circuit.label} />
                  <p className="mt-1 text-xs text-muted">{circuit.help}</p>
                </div>
              </div>
              <div className="px-5 pb-1 text-xs text-muted">
                {healthy} of {s.upstreams.length} upstreams receiving traffic
              </div>
              <ul className="mt-2 divide-y divide-line border-t border-line">
                {s.upstreams.map((u) => (
                  <li key={u.url} className="flex flex-wrap items-center justify-between gap-2 px-5 py-2.5">
                    <span className="font-mono text-[13px] text-fg">{u.url}</span>
                    <span className="flex items-center gap-4 text-xs text-muted">
                      <span>weight {u.weight}</span>
                      <span className="tabular w-14 text-right">{u.health === "unhealthy" ? "—" : `${u.latencyMs} ms`}</span>
                      <span className="w-20">
                        <StatusPill tone={healthTone(u.health)} label={u.health[0].toUpperCase() + u.health.slice(1)} />
                      </span>
                    </span>
                  </li>
                ))}
              </ul>
            </Card>
          );
        })}
      </div>
    </>
  );
}
