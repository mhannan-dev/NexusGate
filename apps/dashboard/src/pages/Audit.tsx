import { useMemo, useState } from "react";
import { Search } from "lucide-react";
import { auditLog } from "../data/mock";
import { Card, Input, PageHeader, Select, TableWrap, cx, td, th } from "../components/ui";

const categories = ["all", "config", "route", "key", "policy", "member", "upstream"];

export function Audit() {
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState("all");

  const rows = useMemo(
    () =>
      auditLog.filter(
        (e) =>
          (category === "all" || e.action.startsWith(`${category}.`)) &&
          `${e.actor} ${e.action} ${e.resource}`.toLowerCase().includes(query.toLowerCase()),
      ),
    [query, category],
  );

  return (
    <>
      <PageHeader title="Audit log" description="Every administrative change in this organization. Secrets and key values are never recorded." />
      <div className="mb-4 flex flex-col gap-2 sm:flex-row">
        <label className="relative flex-1">
          <span className="sr-only">Search audit log</span>
          <Search size={16} className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted" aria-hidden />
          <Input placeholder="Search by actor, action or resource" value={query} onChange={(e) => setQuery(e.target.value)} className="pl-9" />
        </label>
        <Select value={category} onChange={(e) => setCategory(e.target.value)} className="sm:w-44" aria-label="Filter by category">
          {categories.map((c) => (
            <option key={c} value={c}>
              {c === "all" ? "All categories" : c[0].toUpperCase() + c.slice(1)}
            </option>
          ))}
        </Select>
      </div>
      <Card>
        <TableWrap>
          <table className="w-full">
            <thead className="border-b border-line">
              <tr>
                <th className={th}>Time</th>
                <th className={th}>Actor</th>
                <th className={th}>Action</th>
                <th className={th}>Resource</th>
                <th className={th}>Source IP</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {rows.map((e) => (
                <tr key={e.id}>
                  <td className={cx(td, "tabular font-mono text-[13px] text-muted")}>{e.time}</td>
                  <td className={cx(td, "font-medium")}>{e.actor}</td>
                  <td className={td}>
                    <span className="rounded-md bg-subtle px-1.5 py-0.5 font-mono text-xs text-fg">{e.action}</span>
                  </td>
                  <td className={td}>{e.resource}</td>
                  <td className={cx(td, "font-mono text-[13px] text-muted")}>{e.ip}</td>
                </tr>
              ))}
              {rows.length === 0 && (
                <tr>
                  <td colSpan={5} className="px-5 py-12 text-center text-sm text-muted">
                    No entries match these filters.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </TableWrap>
      </Card>
    </>
  );
}
