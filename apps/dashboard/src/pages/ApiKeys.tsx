import { useState } from "react";
import { AlertTriangle, Check, Copy, Plus } from "lucide-react";
import { allScopes, type ApiKey, type KeyStatus } from "../data/mock";
import { useApp } from "../state/app";
import { Badge, Button, Card, Checkbox, Field, Input, Modal, PageHeader, Select, StatusPill, TableWrap, cx, td, th, type StatusTone } from "../components/ui";

const statusTone: Record<KeyStatus, { tone: StatusTone; label: string }> = {
  active: { tone: "good", label: "Active" },
  expired: { tone: "warning", label: "Expired" },
  revoked: { tone: "neutral", label: "Revoked" },
};

const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789";
const randomToken = (n: number) => Array.from(crypto.getRandomValues(new Uint32Array(n)), (v) => alphabet[v % alphabet.length]).join("");

function IssueKeyModal({ onClose }: { onClose: () => void }) {
  const { addKey, showToast } = useApp();
  const [name, setName] = useState("");
  const [scopes, setScopes] = useState<string[]>(["proxy:invoke"]);
  const [days, setDays] = useState("90");
  const [secret, setSecret] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const issue = () => {
    const prefix = `ng_live_${randomToken(4)}`;
    const full = `${prefix}_${randomToken(32)}`;
    const today = new Date();
    const expires = new Date(today.getTime() + Number(days) * 86_400_000);
    const key: ApiKey = {
      id: `key_${randomToken(4)}`,
      name: name.trim(),
      prefix,
      scopes,
      createdAt: today.toISOString().slice(0, 10),
      expiresAt: expires.toISOString().slice(0, 10),
      lastUsed: "Never",
      status: "active",
    };
    addKey(key);
    setSecret(full);
    showToast(`Issued key “${key.name}”.`);
  };

  const copy = async () => {
    if (!secret) return;
    try {
      await navigator.clipboard.writeText(secret);
      setCopied(true);
    } catch {
      // Clipboard can be blocked; the key stays visible for manual copy.
    }
  };

  if (secret) {
    return (
      <Modal open title="Copy your new key" onClose={onClose} footer={<Button variant="primary" onClick={onClose}>Done</Button>}>
        <p className="flex gap-2 rounded-lg border border-warning/50 bg-warning/10 px-3 py-2 text-sm text-fg" role="alert">
          <AlertTriangle size={16} className="mt-0.5 shrink-0 text-warning" aria-hidden />
          This is the only time the full key is shown. NexusGate stores a SHA-256 digest, not the key itself.
        </p>
        <div className="flex items-center gap-2">
          <code className="flex-1 overflow-x-auto rounded-lg border border-line bg-subtle px-3 py-2 font-mono text-xs text-fg">{secret}</code>
          <Button onClick={copy} icon={copied ? <Check size={16} /> : <Copy size={16} />}>
            {copied ? "Copied" : "Copy"}
          </Button>
        </div>
      </Modal>
    );
  }

  return (
    <Modal
      open
      title="Issue API key"
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" onClick={issue} disabled={!name.trim() || scopes.length === 0}>
            Issue key
          </Button>
        </>
      }
    >
      <Field label="Name" hint="Who or what will use this key.">
        <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Partner — Initech" autoFocus />
      </Field>
      <fieldset>
        <legend className="mb-1.5 text-sm font-medium text-fg">Scopes</legend>
        <div className="grid grid-cols-2 gap-2">
          {allScopes.map((s) => (
            <Checkbox
              key={s}
              label={<span className="font-mono text-xs">{s}</span>}
              checked={scopes.includes(s)}
              onChange={(on) => setScopes(on ? [...scopes, s] : scopes.filter((x) => x !== s))}
            />
          ))}
        </div>
      </fieldset>
      <Field label="Expires after">
        <Select value={days} onChange={(e) => setDays(e.target.value)}>
          <option value="30">30 days</option>
          <option value="90">90 days</option>
          <option value="365">1 year</option>
        </Select>
      </Field>
    </Modal>
  );
}

export function ApiKeys() {
  const { keys, revokeKey, showToast } = useApp();
  const [issuing, setIssuing] = useState(false);
  const [revoking, setRevoking] = useState<ApiKey | null>(null);

  return (
    <>
      <PageHeader
        title="API keys"
        description="Keys that clients send to call routes. Only a prefix is shown after a key is issued."
        actions={
          <Button variant="primary" icon={<Plus size={16} />} onClick={() => setIssuing(true)}>
            Issue key
          </Button>
        }
      />
      <Card>
        <TableWrap>
          <table className="w-full">
            <thead className="border-b border-line">
              <tr>
                <th className={th}>Name</th>
                <th className={th}>Key</th>
                <th className={th}>Scopes</th>
                <th className={th}>Expires</th>
                <th className={th}>Last used</th>
                <th className={th}>Status</th>
                <th className={th}>
                  <span className="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {keys.map((k) => (
                <tr key={k.id} className={cx(k.status !== "active" && "text-muted")}>
                  <td className={cx(td, "font-medium")}>{k.name}</td>
                  <td className={cx(td, "font-mono text-[13px]")}>{k.prefix}…</td>
                  <td className={td}>
                    <div className="flex flex-wrap gap-1">
                      {k.scopes.map((s) => (
                        <Badge key={s}>{s}</Badge>
                      ))}
                    </div>
                  </td>
                  <td className={cx(td, "tabular")}>{k.expiresAt}</td>
                  <td className={cx(td, "text-muted")}>{k.lastUsed}</td>
                  <td className={td}>
                    <StatusPill {...statusTone[k.status]} />
                  </td>
                  <td className={cx(td, "text-right")}>
                    {k.status === "active" && (
                      <Button variant="danger-ghost" onClick={() => setRevoking(k)}>
                        Revoke
                      </Button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </TableWrap>
      </Card>

      {issuing && <IssueKeyModal onClose={() => setIssuing(false)} />}

      <Modal
        open={revoking !== null}
        title="Revoke this key?"
        onClose={() => setRevoking(null)}
        footer={
          <>
            <Button onClick={() => setRevoking(null)}>Cancel</Button>
            <Button
              variant="danger"
              onClick={() => {
                if (!revoking) return;
                revokeKey(revoking.id);
                showToast(`Revoked “${revoking.name}”. Gateways reject it after the next config sync.`, "info");
                setRevoking(null);
              }}
            >
              Revoke key
            </Button>
          </>
        }
      >
        <p className="text-sm text-fg">
          Requests using <span className="font-mono">{revoking?.prefix}…</span> ({revoking?.name}) will be rejected with{" "}
          <span className="font-mono">401</span>. This cannot be undone.
        </p>
      </Modal>
    </>
  );
}
