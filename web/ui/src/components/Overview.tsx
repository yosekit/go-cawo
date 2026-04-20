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

const axisStyle = { color: "#8b9bb8", font: { size: 11 } as const };
const gridColor = "rgba(94, 234, 212, 0.06)";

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
      className="section"
      id="overview"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="section-head">
        <h2 className="section-title">Обзор</h2>
        <p className="section-purpose">Ключевые показатели и распределение по регионам.</p>
      </div>

      {err && <p className="form-msg err">{err}</p>}

      <div className="stats-grid">
        <motion.div
          className="stat-card"
          initial={{ opacity: 0, scale: 0.96 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.05, duration: 0.35 }}
        >
          <h3>Всего задач</h3>
          <div className="value">{stats ? fmtNum(stats.total_jobs) : "—"}</div>
        </motion.div>
        <motion.div
          className="stat-card"
          initial={{ opacity: 0, scale: 0.96 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.1, duration: 0.35 }}
        >
          <h3>CO₂ сэкономлено</h3>
          <div className="value">{stats ? `${fmtNum(stats.total_co2_saved_kg)} kg` : "—"}</div>
        </motion.div>
        <motion.div
          className="stat-card"
          initial={{ opacity: 0, scale: 0.96 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.15, duration: 0.35 }}
        >
          <h3>Активные</h3>
          <div className="value">{stats ? fmtNum(stats.active_jobs) : "—"}</div>
        </motion.div>
        <motion.div
          className="stat-card"
          initial={{ opacity: 0, scale: 0.96 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.2, duration: 0.35 }}
        >
          <h3>Средняя интенсивность</h3>
          <div className="value">{stats ? `${fmtNum(stats.avg_carbon_intensity)} g/kWh` : "—"}</div>
        </motion.div>
      </div>

      <div className="charts-grid">
        <div className="chart-card">
          <h2>Задачи по регионам</h2>
          <div className="chart-wrap">
            {regions.length > 0 ? (
              <Bar
                data={{
                  labels: regions,
                  datasets: [
                    {
                      label: "Jobs",
                      data: jobCounts,
                      backgroundColor: "rgba(45, 212, 191, 0.65)",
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
              <p className="section-purpose">Нет данных по регионам</p>
            )}
          </div>
        </div>
        <div className="chart-card">
          <h2>Углеродная интенсивность, gCO₂/kWh</h2>
          <div className="chart-wrap">
            {regions.length > 0 ? (
              <Line
                data={{
                  labels: regions,
                  datasets: [
                    {
                      label: "gCO₂/kWh",
                      data: carbons,
                      borderColor: "rgb(96, 165, 250)",
                      backgroundColor: "rgba(96, 165, 250, 0.12)",
                      tension: 0.25,
                      fill: true,
                    },
                  ],
                }}
                options={chartOpts}
              />
            ) : (
              <p className="section-purpose">Нет данных</p>
            )}
          </div>
        </div>
      </div>
    </motion.section>
  );
}
