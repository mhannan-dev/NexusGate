// Mock data for the UI prototype. Shapes follow the data model in NexusGate.md;
// nothing here is fetched from the real management backend.

export type HttpMethod = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
export type Health = "healthy" | "degraded" | "unhealthy";

function seeded(seed: number) {
  let s = seed;
  return () => {
    s = (s * 1664525 + 1013904223) % 4294967296;
    return s / 4294967296;
  };
}

const rand = seeded(42);
const minuteLabel = (i: number) => {
  const total = 20 * 60 + i; // 20:00 onward
  const h = Math.floor(total / 60);
  const m = total % 60;
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}`;
};

export interface TrafficPoint {
  time: string;
  requests: number;
  p50: number;
  p95: number;
  p99: number;
}

export const traffic: TrafficPoint[] = Array.from({ length: 60 }, (_, i) => {
  const spike = i >= 41 && i <= 44 ? 1 : 0;
  const requests = Math.round(19500 + 2600 * Math.sin(i / 8) + rand() * 1400 + spike * 4200);
  const p50 = +(1.0 + rand() * 0.25 + spike * 0.4).toFixed(2);
  const p95 = +(2.2 + rand() * 0.5 + spike * 2.1).toFixed(2);
  const p99 = +(3.4 + rand() * 0.8 + spike * 5.6).toFixed(2);
  return { time: minuteLabel(i), requests, p50, p95, p99 };
});

export const statusBreakdown = [
  { key: "2xx", label: "2xx success", count: 1_245_310 },
  { key: "4xx", label: "4xx client error", count: 24_880 },
  { key: "5xx", label: "5xx server error", count: 3_120 },
];

export interface Replica {
  id: string;
  address: string;
  configVersion: number;
  health: Health;
  uptime: string;
  rps: number;
}

export const replicas: Replica[] = [
  { id: "gateway-1", address: "10.0.4.11:8080", configVersion: 42, health: "healthy", uptime: "6d 4h", rps: 182 },
  { id: "gateway-2", address: "10.0.4.12:8080", configVersion: 42, health: "healthy", uptime: "6d 4h", rps: 175 },
];

export interface Route {
  id: string;
  host: string;
  path: string;
  methods: HttpMethod[];
  service: string;
  priority: number;
  policies: string[];
  enabled: boolean;
  rps: number;
  p99: number;
  errorRate: number;
}

export const routes: Route[] = [
  { id: "rt_01", host: "api.acme.test", path: "/orders", methods: ["GET", "POST"], service: "orders", priority: 100, policies: ["api-key-auth", "rate-limit-standard"], enabled: true, rps: 96, p99: 3.9, errorRate: 0.12 },
  { id: "rt_02", host: "api.acme.test", path: "/orders/{id}", methods: ["GET", "PATCH", "DELETE"], service: "orders", priority: 90, policies: ["api-key-auth", "rate-limit-standard"], enabled: true, rps: 71, p99: 4.2, errorRate: 0.31 },
  { id: "rt_03", host: "api.acme.test", path: "/payments", methods: ["POST"], service: "payments", priority: 100, policies: ["jwt-auth", "rate-limit-strict"], enabled: true, rps: 38, p99: 6.8, errorRate: 1.42 },
  { id: "rt_04", host: "api.acme.test", path: "/catalog", methods: ["GET"], service: "catalog", priority: 80, policies: ["response-cache"], enabled: true, rps: 112, p99: 2.1, errorRate: 0.02 },
  { id: "rt_05", host: "api.acme.test", path: "/catalog/{sku}", methods: ["GET"], service: "catalog", priority: 70, policies: ["response-cache"], enabled: true, rps: 24, p99: 2.4, errorRate: 0.05 },
  { id: "rt_06", host: "internal.acme.test", path: "/reports", methods: ["GET"], service: "reporting", priority: 50, policies: ["jwt-auth", "ip-allowlist"], enabled: true, rps: 5, p99: 11.3, errorRate: 0.0 },
  { id: "rt_07", host: "api.acme.test", path: "/users", methods: ["GET", "POST"], service: "identity", priority: 100, policies: ["jwt-auth"], enabled: true, rps: 11, p99: 3.1, errorRate: 0.4 },
  { id: "rt_08", host: "api.acme.test", path: "/legacy/export", methods: ["GET"], service: "reporting", priority: 10, policies: ["jwt-auth"], enabled: false, rps: 0, p99: 0, errorRate: 0 },
];

export interface Upstream {
  url: string;
  weight: number;
  health: Health;
  latencyMs: number;
}

export interface Service {
  id: string;
  name: string;
  protocol: "http";
  balancing: "round-robin";
  circuit: "closed" | "open" | "half-open";
  upstreams: Upstream[];
}

export const services: Service[] = [
  { id: "svc_orders", name: "orders", protocol: "http", balancing: "round-robin", circuit: "closed", upstreams: [
    { url: "http://10.0.8.21:9001", weight: 1, health: "healthy", latencyMs: 18 },
    { url: "http://10.0.8.22:9001", weight: 1, health: "healthy", latencyMs: 21 },
  ] },
  { id: "svc_payments", name: "payments", protocol: "http", balancing: "round-robin", circuit: "half-open", upstreams: [
    { url: "http://10.0.8.31:9002", weight: 1, health: "healthy", latencyMs: 44 },
    { url: "http://10.0.8.32:9002", weight: 1, health: "unhealthy", latencyMs: 0 },
  ] },
  { id: "svc_catalog", name: "catalog", protocol: "http", balancing: "round-robin", circuit: "closed", upstreams: [
    { url: "http://10.0.8.41:9003", weight: 2, health: "healthy", latencyMs: 9 },
    { url: "http://10.0.8.42:9003", weight: 1, health: "healthy", latencyMs: 12 },
    { url: "http://10.0.8.43:9003", weight: 1, health: "degraded", latencyMs: 96 },
  ] },
  { id: "svc_reporting", name: "reporting", protocol: "http", balancing: "round-robin", circuit: "closed", upstreams: [
    { url: "http://10.0.8.51:9004", weight: 1, health: "healthy", latencyMs: 130 },
  ] },
  { id: "svc_identity", name: "identity", protocol: "http", balancing: "round-robin", circuit: "closed", upstreams: [
    { url: "http://10.0.8.61:9005", weight: 1, health: "healthy", latencyMs: 15 },
  ] },
];

export type KeyStatus = "active" | "expired" | "revoked";

export interface ApiKey {
  id: string;
  name: string;
  prefix: string;
  scopes: string[];
  createdAt: string;
  expiresAt: string;
  lastUsed: string;
  status: KeyStatus;
}

export const apiKeys: ApiKey[] = [
  { id: "key_01", name: "Mobile app (production)", prefix: "ng_live_7Hk2", scopes: ["proxy:invoke"], createdAt: "2026-09-02", expiresAt: "2027-09-02", lastUsed: "2 min ago", status: "active" },
  { id: "key_02", name: "Partner — Globex", prefix: "ng_live_Qm9x", scopes: ["proxy:invoke"], createdAt: "2026-10-14", expiresAt: "2027-01-12", lastUsed: "1 h ago", status: "active" },
  { id: "key_03", name: "CI deploy bot", prefix: "ng_live_b4Tz", scopes: ["routes:read", "routes:write", "config:publish"], createdAt: "2026-08-21", expiresAt: "2027-02-17", lastUsed: "3 d ago", status: "active" },
  { id: "key_04", name: "Load test (k6)", prefix: "ng_test_Lw0p", scopes: ["proxy:invoke"], createdAt: "2026-07-01", expiresAt: "2026-10-01", lastUsed: "58 d ago", status: "expired" },
  { id: "key_05", name: "Old reporting script", prefix: "ng_live_r8Vd", scopes: ["routes:read"], createdAt: "2026-03-11", expiresAt: "2027-03-11", lastUsed: "—", status: "revoked" },
];

export const allScopes = ["proxy:invoke", "routes:read", "routes:write", "keys:manage", "config:publish", "audit:read"];

export type PolicyType = "api-key-auth" | "jwt-auth" | "rate-limit" | "ip-allowlist" | "cache";

export interface Policy {
  id: string;
  name: string;
  type: PolicyType;
  description: string;
  settings: [string, string][];
  failMode?: "fail-closed" | "fail-open";
}

export const policies: Policy[] = [
  { id: "api-key-auth", name: "API key auth", type: "api-key-auth", description: "Requires a valid, unexpired key with the proxy:invoke scope.", settings: [["Header", "X-API-Key"], ["Digest", "SHA-256"]] },
  { id: "jwt-auth", name: "JWT auth", type: "jwt-auth", description: "Verifies signature, issuer, audience and expiry against the identity provider's JWKS.", settings: [["Issuer", "https://id.acme.test"], ["Audience", "nexusgate"], ["JWKS cache", "10 min"]] },
  { id: "rate-limit-standard", name: "Rate limit — standard", type: "rate-limit", description: "Token bucket shared across replicas through Redis. Returns 429 with Retry-After.", settings: [["Limit", "600 req / min"], ["Burst", "100"], ["Key", "API key"]], failMode: "fail-open" },
  { id: "rate-limit-strict", name: "Rate limit — strict", type: "rate-limit", description: "Lower quota for payment endpoints. Blocks traffic if Redis is unavailable.", settings: [["Limit", "60 req / min"], ["Burst", "10"], ["Key", "API key"]], failMode: "fail-closed" },
  { id: "ip-allowlist", name: "Internal IP allowlist", type: "ip-allowlist", description: "Allows requests only from the office and VPN ranges.", settings: [["Ranges", "10.0.0.0/8, 192.168.10.0/24"]] },
  { id: "response-cache", name: "Response cache", type: "cache", description: "Opt-in cache with tenant-aware keys for safe GET requests.", settings: [["TTL", "60 s"], ["Max entry", "256 KiB"]] },
];

export interface ConfigVersion {
  version: number;
  checksum: string;
  publishedBy: string;
  publishedAt: string;
  summary: string;
}

export const configVersions: ConfigVersion[] = [
  { version: 42, checksum: "sha256:9f3c…a1e0", publishedBy: "ci-deploy-bot", publishedAt: "Today, 19:48", summary: "Add /catalog/{sku} route with response cache" },
  { version: 41, checksum: "sha256:41b7…07dd", publishedBy: "a.rahman", publishedAt: "Today, 14:02", summary: "Lower strict rate limit to 60 req/min" },
  { version: 40, checksum: "sha256:c022…9b14", publishedBy: "a.rahman", publishedAt: "Yesterday, 17:31", summary: "Mark payments upstream 10.0.8.32 as weight 1" },
  { version: 39, checksum: "sha256:77e1…f3c2", publishedBy: "s.karim", publishedAt: "24 Nov, 11:09", summary: "Disable /legacy/export route" },
  { version: 38, checksum: "sha256:0ad4…6e58", publishedBy: "ci-deploy-bot", publishedAt: "22 Nov, 09:40", summary: "Rotate JWT audience to nexusgate" },
];

export interface AuditEntry {
  id: string;
  time: string;
  actor: string;
  action: string;
  resource: string;
  ip: string;
}

export const auditLog: AuditEntry[] = [
  { id: "a1", time: "19:48:02", actor: "ci-deploy-bot", action: "config.publish", resource: "config v42", ip: "10.0.2.15" },
  { id: "a2", time: "19:47:55", actor: "ci-deploy-bot", action: "route.create", resource: "rt_05 /catalog/{sku}", ip: "10.0.2.15" },
  { id: "a3", time: "16:20:11", actor: "a.rahman", action: "key.issue", resource: "key_03 CI deploy bot", ip: "192.168.10.24" },
  { id: "a4", time: "14:02:40", actor: "a.rahman", action: "config.publish", resource: "config v41", ip: "192.168.10.24" },
  { id: "a5", time: "14:01:58", actor: "a.rahman", action: "policy.update", resource: "rate-limit-strict", ip: "192.168.10.24" },
  { id: "a6", time: "11:15:03", actor: "s.karim", action: "key.revoke", resource: "key_05 Old reporting script", ip: "192.168.10.31" },
  { id: "a7", time: "10:42:19", actor: "s.karim", action: "member.invite", resource: "user n.hossain (viewer)", ip: "192.168.10.31" },
  { id: "a8", time: "09:05:47", actor: "system", action: "upstream.unhealthy", resource: "payments 10.0.8.32:9002", ip: "—" },
];

export const recentErrors = [
  { time: "20:43:12", route: "POST /payments", status: 503, message: "Circuit half-open: upstream 10.0.8.32 unhealthy", traceId: "4bf92f3577b34da6" },
  { time: "20:42:58", route: "POST /payments", status: 504, message: "Upstream response headers exceeded 30 s", traceId: "a3ce929d0e0e4736" },
  { time: "20:41:30", route: "GET /orders/{id}", status: 502, message: "Connection refused by 10.0.8.22:9001", traceId: "00f067aa0ba902b7" },
  { time: "20:39:04", route: "GET /catalog", status: 429, message: "Rate limit exceeded for key ng_live_Qm9x", traceId: "e457b5a2e4d86bd1" },
];

export const organizations = ["Acme Corp", "Globex", "Initech"];
