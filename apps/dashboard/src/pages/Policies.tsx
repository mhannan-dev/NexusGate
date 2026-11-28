import { Database, Fingerprint, Gauge, KeyRound, ShieldCheck } from "lucide-react";
import { policies, type PolicyType } from "../data/mock";
import { useApp } from "../state/app";
import { Badge, Card, PageHeader } from "../components/ui";

const typeMeta: Record<PolicyType, { label: string; icon: typeof KeyRound }> = {
  "api-key-auth": { label: "Authentication", icon: KeyRound },
  "jwt-auth": { label: "Authentication", icon: Fingerprint },
  "rate-limit": { label: "Rate limit", icon: Gauge },
  "ip-allowlist": { label: "Access control", icon: ShieldCheck },
  cache: { label: "Caching", icon: Database },
};

export function Policies() {
  const { routes } = useApp();
  return (
    <>
      <PageHeader title="Policies" description="Reusable rules that routes apply before a request reaches the upstream." />
      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
        {policies.map((p) => {
          const meta = typeMeta[p.type];
          const Icon = meta.icon;
          const attached = routes.filter((r) => r.policies.includes(p.id)).length;
          return (
            <Card key={p.id} className="flex flex-col">
              <div className="flex items-start gap-3 px-5 pt-5">
                <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-accent-soft text-accent-soft-fg">
                  <Icon size={18} aria-hidden />
                </span>
                <div className="min-w-0">
                  <h2 className="text-sm font-semibold text-fg">{p.name}</h2>
                  <p className="text-xs text-muted">{meta.label}</p>
                </div>
              </div>
              <p className="px-5 pt-3 text-sm text-muted">{p.description}</p>
              <dl className="mx-5 mt-4 space-y-1.5 rounded-lg bg-subtle px-3 py-2.5">
                {p.settings.map(([k, v]) => (
                  <div key={k} className="flex justify-between gap-3 text-xs">
                    <dt className="text-muted">{k}</dt>
                    <dd className="truncate text-right font-mono text-fg">{v}</dd>
                  </div>
                ))}
              </dl>
              <div className="mt-auto flex flex-wrap items-center gap-2 px-5 pt-4 pb-5">
                <Badge tone="accent">
                  Used by {attached} {attached === 1 ? "route" : "routes"}
                </Badge>
                {p.failMode && (
                  <Badge>{p.failMode === "fail-closed" ? "Fails closed if Redis is down" : "Fails open if Redis is down"}</Badge>
                )}
              </div>
            </Card>
          );
        })}
      </div>
    </>
  );
}
