import { Area, AreaChart, CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { ArrowDownRight, ArrowUpRight } from "lucide-react";
import type { TrafficPoint } from "../data/mock";
import { useApp } from "../state/app";
import { cx } from "./ui";

const compact = new Intl.NumberFormat("en", { notation: "compact", maximumFractionDigits: 1 });
const full = new Intl.NumberFormat("en");

interface TooltipRow {
  name?: string | number;
  value?: number | string | readonly (number | string)[];
  color?: string;
}

interface TooltipProps {
  active?: boolean;
  payload?: readonly TooltipRow[];
  label?: string | number;
  unit: string;
  format?: (v: number) => string;
}

function ChartTooltip({ active, payload, label, unit, format = (v) => full.format(v) }: TooltipProps) {
  if (!active || !payload?.length) return null;
  return (
    <div className="rounded-lg border border-line bg-surface px-3 py-2 shadow-lg">
      <p className="mb-1 text-xs text-muted">{label}</p>
      {payload.map((row) => (
        <p key={String(row.name)} className="tabular flex items-center gap-2 text-xs text-fg">
          <span className="inline-block h-0.5 w-3 rounded" style={{ background: row.color }} aria-hidden />
          <span className="text-muted">{row.name}</span>
          <span className="ml-auto pl-3 font-semibold">
            {format(Number(row.value))} {unit}
          </span>
        </p>
      ))}
    </div>
  );
}

const axisTick = (color: string) => ({ fill: color, fontSize: 11 });

/** Single series: requests per minute. The card title names it, so there is no legend. */
export function RequestsChart({ data }: { data: TrafficPoint[] }) {
  const { colors } = useApp();
  const stroke = colors.series[0];
  return (
    <div className="h-64 w-full">
      <ResponsiveContainer>
        <AreaChart data={data} margin={{ top: 8, right: 16, bottom: 0, left: 0 }}>
          <CartesianGrid vertical={false} stroke={colors.grid} />
          <XAxis dataKey="time" tick={axisTick(colors.text2)} tickLine={false} axisLine={{ stroke: colors.axis }} interval="preserveStartEnd" minTickGap={40} />
          <YAxis tick={axisTick(colors.text2)} tickLine={false} axisLine={false} width={44} tickFormatter={(v: number) => compact.format(v)} />
          <Tooltip
            cursor={{ stroke: colors.axis, strokeWidth: 1 }}
            content={(p) => <ChartTooltip active={p.active} payload={p.payload as readonly TooltipRow[]} label={p.label} unit="req/min" />}
          />
          <Area
            type="monotone"
            dataKey="requests"
            name="Requests"
            stroke={stroke}
            strokeWidth={2}
            fill={stroke}
            fillOpacity={0.1}
            dot={false}
            activeDot={{ r: 4, fill: stroke, stroke: colors.surface, strokeWidth: 2 }}
            isAnimationActive={false}
          />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  );
}

const latencySeries = [
  { key: "p50", name: "p50" },
  { key: "p95", name: "p95" },
  { key: "p99", name: "p99" },
] as const;

interface EndLabelProps {
  x?: number | string;
  y?: number | string;
  index?: number;
  last: number;
  text: string;
  color: string;
}

function EndLabel({ x, y, index, last, text, color }: EndLabelProps) {
  if (index !== last || x === undefined || y === undefined) return null;
  return (
    <text x={Number(x) + 8} y={Number(y)} dy={4} fill={color} fontSize={11} fontWeight={600}>
      {text}
    </text>
  );
}

/** Three series on one axis (ms): legend above, direct labels at the line ends. */
export function LatencyChart({ data }: { data: TrafficPoint[] }) {
  const { colors } = useApp();
  const last = data.length - 1;
  return (
    <div>
      <ul className="mb-2 flex flex-wrap gap-4 px-1" aria-label="Legend">
        {latencySeries.map((s, i) => (
          <li key={s.key} className="flex items-center gap-1.5 text-xs text-muted">
            <span className="inline-block h-0.5 w-4 rounded" style={{ background: colors.series[i] }} aria-hidden />
            {s.name} added latency
          </li>
        ))}
      </ul>
      <div className="h-56 w-full">
        <ResponsiveContainer>
          <LineChart data={data} margin={{ top: 8, right: 36, bottom: 0, left: 0 }}>
            <CartesianGrid vertical={false} stroke={colors.grid} />
            <XAxis dataKey="time" tick={axisTick(colors.text2)} tickLine={false} axisLine={{ stroke: colors.axis }} interval="preserveStartEnd" minTickGap={40} />
            <YAxis tick={axisTick(colors.text2)} tickLine={false} axisLine={false} width={44} tickFormatter={(v: number) => `${v} ms`} />
            <Tooltip
              cursor={{ stroke: colors.axis, strokeWidth: 1 }}
              content={(p) => (
                <ChartTooltip active={p.active} payload={p.payload as readonly TooltipRow[]} label={p.label} unit="ms" format={(v) => v.toFixed(2)} />
              )}
            />
            {latencySeries.map((s, i) => (
              <Line
                key={s.key}
                type="monotone"
                dataKey={s.key}
                name={s.name}
                stroke={colors.series[i]}
                strokeWidth={2}
                strokeLinecap="round"
                strokeLinejoin="round"
                dot={false}
                activeDot={{ r: 4, fill: colors.series[i], stroke: colors.surface, strokeWidth: 2 }}
                isAnimationActive={false}
                label={<EndLabel last={last} text={s.name} color={colors.text2} />}
              />
            ))}
          </LineChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}

/** One whole split into parts: a tall segmented bar plus a legend that doubles as the table view. */
export function StatusBreakdown({ parts }: { parts: { key: string; label: string; count: number }[] }) {
  const { colors } = useApp();
  const total = parts.reduce((sum, p) => sum + p.count, 0);
  return (
    <div>
      <div className="flex h-7 w-full gap-0.5" role="img" aria-label={parts.map((p) => `${p.label}: ${((p.count / total) * 100).toFixed(1)}%`).join(", ")}>
        {parts.map((p, i) => {
          const share = (p.count / total) * 100;
          if (share === 0) return null;
          return (
            <div
              key={p.key}
              className="flex items-center overflow-visible rounded px-2"
              style={{ width: `${share}%`, minWidth: 3, background: colors.series[i] }}
              title={`${p.label}: ${full.format(p.count)} (${share.toFixed(1)}%)`}
            >
              {share >= 15 && <span className="text-xs font-semibold text-white">{share.toFixed(1)}%</span>}
            </div>
          );
        })}
      </div>
      <table className="mt-4 w-full text-sm">
        <thead className="sr-only">
          <tr>
            <th>Status class</th>
            <th>Requests</th>
            <th>Share</th>
          </tr>
        </thead>
        <tbody>
          {parts.map((p, i) => (
            <tr key={p.key} className="border-t border-line first:border-t-0">
              <td className="py-2">
                <span className="flex items-center gap-2 text-fg">
                  <span className="inline-block size-2.5 rounded-sm" style={{ background: colors.series[i] }} aria-hidden />
                  {p.label}
                </span>
              </td>
              <td className="tabular py-2 text-right text-muted">{full.format(p.count)}</td>
              <td className="tabular w-16 py-2 text-right font-medium text-fg">{((p.count / total) * 100).toFixed(1)}%</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export function StatTile({
  label,
  value,
  delta,
  deltaGood,
  context,
}: {
  label: string;
  value: string;
  delta?: string;
  deltaGood?: boolean;
  context?: string;
}) {
  const up = delta?.startsWith("+");
  return (
    <div className="min-w-0 rounded-xl border border-line bg-surface px-5 py-4">
      <p className="text-sm text-muted">{label}</p>
      <p className="mt-1 text-2xl font-semibold tracking-tight text-fg">{value}</p>
      {delta && (
        <p className="mt-1 flex items-center gap-1 text-xs">
          <span className={cx("inline-flex items-center gap-0.5 font-medium", deltaGood ? "text-good-text" : "text-critical-text")}>
            {up ? <ArrowUpRight size={14} aria-hidden /> : <ArrowDownRight size={14} aria-hidden />}
            {delta}
          </span>
          <span className="text-muted">{context}</span>
        </p>
      )}
      {!delta && context && <p className="mt-1 text-xs text-muted">{context}</p>}
    </div>
  );
}
