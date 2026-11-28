import { useState } from "react";
import { History, Rocket } from "lucide-react";
import { useApp } from "../state/app";
import { Badge, Button, Card, CardHeader, Modal, PageHeader, StatusPill, SyncingPill } from "../components/ui";

export function Config() {
  const { drafts, versions, replicas, publish, rollback } = useApp();
  const [rollbackTo, setRollbackTo] = useState<number | null>(null);
  const latest = versions[0];
  const synced = replicas.filter((r) => r.configVersion === latest.version).length;

  return (
    <>
      <PageHeader
        title="Configuration"
        description="Changes are saved as drafts, published as a versioned snapshot, and delivered to every gateway replica over NATS."
        actions={
          <Button variant="primary" icon={<Rocket size={16} />} disabled={drafts.length === 0} onClick={publish}>
            Publish {drafts.length > 0 ? `${drafts.length} ${drafts.length === 1 ? "change" : "changes"}` : ""}
          </Button>
        }
      />

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <div className="space-y-4 lg:col-span-1">
          <Card>
            <CardHeader title="Active version" />
            <div className="px-5 pb-5">
              <p className="text-3xl font-semibold tracking-tight text-fg">v{latest.version}</p>
              <p className="mt-1 font-mono text-xs text-muted">{latest.checksum}</p>
              <p className="mt-3 text-sm text-fg">{latest.summary}</p>
              <p className="mt-1 text-xs text-muted">
                {latest.publishedBy} · {latest.publishedAt}
              </p>
            </div>
          </Card>

          <Card>
            <CardHeader title="Replica sync" subtitle={`${synced} of ${replicas.length} replicas on v${latest.version}`} />
            <ul className="divide-y divide-line border-t border-line">
              {replicas.map((r) => (
                <li key={r.id} className="flex items-center justify-between px-5 py-3">
                  <span className="font-mono text-sm text-fg">{r.id}</span>
                  {r.configVersion === latest.version ? (
                    <StatusPill tone="good" label={`On v${r.configVersion}`} />
                  ) : (
                    <SyncingPill label={`Syncing v${r.configVersion} → v${latest.version}`} />
                  )}
                </li>
              ))}
            </ul>
            <p className="border-t border-line px-5 py-3 text-xs text-muted">
              A replica that cannot reach NATS keeps serving its last known good version and reports not ready only if it has none.
            </p>
          </Card>
        </div>

        <div className="space-y-4 lg:col-span-2">
          <Card>
            <CardHeader title="Unpublished changes" subtitle="Drafts are validated together before a new version is created." />
            {drafts.length === 0 ? (
              <p className="border-t border-line px-5 py-8 text-center text-sm text-muted">No drafts. Edit routes to stage a change.</p>
            ) : (
              <ul className="divide-y divide-line border-t border-line">
                {drafts.map((d) => (
                  <li key={d.id} className="flex items-center gap-3 px-5 py-3 text-sm text-fg">
                    <Badge tone="accent">Draft</Badge>
                    {d.description}
                  </li>
                ))}
              </ul>
            )}
          </Card>

          <Card>
            <CardHeader title="Version history" />
            <ol className="border-t border-line">
              {versions.map((v, i) => (
                <li key={v.version} className="flex flex-col gap-2 border-b border-line px-5 py-3 last:border-b-0 sm:flex-row sm:items-center">
                  <div className="flex w-16 shrink-0 items-center gap-2">
                    <span className="font-mono text-sm font-semibold text-fg">v{v.version}</span>
                  </div>
                  <div className="min-w-0 flex-1">
                    <p className="text-sm text-fg">{v.summary}</p>
                    <p className="mt-0.5 text-xs text-muted">
                      {v.publishedBy} · {v.publishedAt} · <span className="font-mono">{v.checksum}</span>
                    </p>
                  </div>
                  {i === 0 ? (
                    <Badge tone="accent">Active</Badge>
                  ) : (
                    <Button variant="ghost" icon={<History size={16} />} onClick={() => setRollbackTo(v.version)}>
                      Roll back
                    </Button>
                  )}
                </li>
              ))}
            </ol>
          </Card>
        </div>
      </div>

      <Modal
        open={rollbackTo !== null}
        title={`Roll back to v${rollbackTo}?`}
        onClose={() => setRollbackTo(null)}
        footer={
          <>
            <Button onClick={() => setRollbackTo(null)}>Cancel</Button>
            <Button
              variant="primary"
              onClick={() => {
                if (rollbackTo !== null) rollback(rollbackTo);
                setRollbackTo(null);
              }}
            >
              Publish rollback
            </Button>
          </>
        }
      >
        <p className="text-sm text-fg">
          This publishes a new version, v{latest.version + 1}, with the contents of v{rollbackTo}. History is kept, so you can roll forward again.
        </p>
      </Modal>
    </>
  );
}
