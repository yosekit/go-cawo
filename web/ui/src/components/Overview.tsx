import { useCallback, useEffect, useState } from "react";
import { motion } from "framer-motion";
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  PointElement,
  LineElement,
  Filler,
  Tooltip,
  Legend,
} from "chart.js";
import { Bar, Line } from "react-chartjs-2";
import type { Stats } from "../types";
import { fetchStats } from "../api";

ChartJS.register(
  CategoryScale,
  LinearScale,
  BarElement,
  PointElement,
  LineElement,
  Filler,
  Tooltip,
  Legend,
);

function fmtNum(n: number | null | undefined) {
  if (n === null || n === undefined || Number.isNaN(n)) return "—";
  return Number(n).toLocaleString("ru-RU", { maximumFractionDigits: 2 });
}

const axisStyle = { color: "#a1a1aa", font: { size: 11 } as const };
const gridColor = "rgba(39, 39, 42, 0.9)";

const chartOpts = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: { legend: { display: false } },
  scales: {
    x: { ticks: axisStyle, grid: { color: gridColor } },
    y: { ticks: axisStyle, grid: { color: gridColor }, beginAtZero: true },
  },
};

export function Overview({ onTick }: { onTick?: number }) {
  const [stats, setStats] = useState<Stats | null>(null);
  const [err, setErr] = useState<string | null>(null);

  const load = useCallback(() => {
    fetchStats()
      .then((d) => {
        setStats(d as Stats);
        setErr(null);
      })
      .catch((e: Error) => setErr(e.message));
  }, []);

  useEffect(() => {
    load();
  }, [onTick, load]);

  useEffect(() => {
    const id = setInterval(load, 5000);
    return () => clearInterval(id);
  }, [load]);

  const regions = stats ? Object.keys(stats.jobs_by_region || {}).sort() : [];
  const jobCounts = regions.map((r) => stats!.jobs_by_region[r]);
  const carbons = regions.map((r) => (stats!.carbon_by_region && stats!.carbon_by_region[r]) || 0);

  return (
    <motion.section
      className="mb-12 scroll-mt-8"
      id="overview"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="mb-5">
        <h2 className="mb-1 text-xl font-semibold tracking-[-0.02em] text-fg">Обзор</h2>
        <p className="m-0 text-[0.95rem] leading-relaxed text-muted">Ключевые показатели и распределение по регионам.</p>
      </div>

      {err && <p className="text-sm text-red-400">{err}</p>}

      <div className="mb-6 grid grid-cols-[repeat(auto-fill,minmax(200px,1fr))] gap-4">
        <motion.div
          className="rounded-lg border border-border bg-surface px-5 py-4"
          initial={{ opacity: 0, scale: 0.96 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.05, duration: 0.35 }}
        >
          <h3 className="mb-1 text-[0.78rem] font-medium uppercase tracking-wide text-muted">Всего задач</h3>
          <div className="text-[1.65rem] font-semibold tabular-nums text-fg">{stats ? fmtNum(stats.total_jobs) : "—"}</div>
        </motion.div>
        <motion.div
          className="rounded-lg border border-border bg-surface px-5 py-4"
          initial={{ opacity: 0, scale: 0.96 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.1, duration: 0.35 }}
        >
          <h3 className="mb-1 text-[0.78rem] font-medium uppercase tracking-wide text-muted">CO₂ сэкономлено</h3>
          <div className="text-[1.65rem] font-semibold tabular-nums text-fg">
            {stats ? `${fmtNum(stats.total_co2_saved_kg)} kg` : "—"}
          </div>
        </motion.div>
        <motion.div
          className="rounded-lg border border-border bg-surface px-5 py-4"
          initial={{ opacity: 0, scale: 0.96 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.15, duration: 0.35 }}
        >
          <h3 className="mb-1 text-[0.78rem] font-medium uppercase tracking-wide text-muted">Активные</h3>
          <div className="text-[1.65rem] font-semibold tabular-nums text-fg">{stats ? fmtNum(stats.active_jobs) : "—"}</div>
        </motion.div>
        <motion.div
          className="rounded-lg border border-border bg-surface px-5 py-4"
          initial={{ opacity: 0, scale: 0.96 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.2, duration: 0.35 }}
        >
          <h3 className="mb-1 text-[0.78rem] font-medium uppercase tracking-wide text-muted">Средняя интенсивность</h3>
          <div className="text-[1.65rem] font-semibold tabular-nums text-fg">
            {stats ? `${fmtNum(stats.avg_carbon_intensity)} g/kWh` : "—"}
          </div>
        </motion.div>
      </div>

      <div className="grid grid-cols-[repeat(auto-fit,minmax(320px,1fr))] gap-5">
        <div className="min-h-[280px] rounded-lg border border-border bg-surface p-5">
          <h2 className="mb-4 text-base font-semibold tracking-[-0.02em] text-fg">Задачи по регионам</h2>
          <div className="relative h-[220px]">
            {regions.length > 0 ? (
              <Bar
                data={{
                  labels: regions,
                  datasets: [
                    {
                      label: "Jobs",
                      data: jobCounts,
                      backgroundColor: "rgba(161, 161, 170, 0.55)",
                      borderRadius: 6,
                    },
                  ],
                }}
                options={{
                  ...chartOpts,
                  scales: {
                    ...chartOpts.scales,
                    y: {
                      ...chartOpts.scales.y,
                      ticks: { ...axisStyle, precision: 0 },
                    },
                  },
                }}
              />
            ) : (
              <p className="m-0 text-[0.95rem] leading-relaxed text-muted">Нет данных по регионам</p>
            )}
          </div>
        </div>
        <div className="min-h-[280px] rounded-lg border border-border bg-surface p-5">
          <h2 className="mb-4 text-base font-semibold tracking-[-0.02em] text-fg">Углеродная интенсивность, gCO₂/kWh</h2>
          <div className="relative h-[220px]">
            {regions.length > 0 ? (
              <Line
                data={{
                  labels: regions,
                  datasets: [
                    {
                      label: "gCO₂/kWh",
                      data: carbons,
                      borderColor: "rgb(161, 161, 170)",
                      backgroundColor: "rgba(161, 161, 170, 0.08)",
                      tension: 0.25,
                      fill: true,
                    },
                  ],
                }}
                options={chartOpts}
              />
            ) : (
              <p className="m-0 text-[0.95rem] leading-relaxed text-muted">Нет данных</p>
            )}
          </div>
        </div>
      </div>
    </motion.section>
  );
}
