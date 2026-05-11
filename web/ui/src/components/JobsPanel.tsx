import { FormEvent, useCallback, useEffect, useState } from "react";
import { motion } from "framer-motion";
import type { JobRow } from "../types";
import { createJob, deleteJob, fetchJobs } from "../api";

function fmtNum(n: number | null | undefined) {
  if (n === null || n === undefined || Number.isNaN(n)) return "—";
  return Number(n).toLocaleString("ru-RU", { maximumFractionDigits: 2 });
}

const inputCls =
  "w-full rounded-md border border-border bg-black px-2.5 py-2 text-sm leading-relaxed text-fg focus:border-zinc-600 focus:outline-none focus:ring-0";
const labelCls = "flex flex-col gap-1.5 text-[0.8rem] leading-relaxed text-muted";
const btnPrimary =
  "inline-flex items-center justify-center rounded-md border border-border border-t border-t-white/15 bg-gradient-to-b from-zinc-700 to-zinc-950 px-4 py-2 text-sm font-semibold leading-relaxed text-fg transition-colors hover:bg-accent hover:from-accent hover:to-accent";
const btnSm =
  "inline-flex items-center justify-center rounded-md border border-border border-t border-t-white/10 bg-gradient-to-b from-white/[0.08] to-white/[0.02] px-2.5 py-1.5 text-xs font-medium leading-relaxed text-fg transition-colors hover:bg-accent";
const btnDanger =
  "inline-flex items-center justify-center rounded-md border border-red-900/40 border-t border-t-red-400/20 bg-gradient-to-b from-red-950/40 to-red-950/10 px-2.5 py-1.5 text-xs font-medium leading-relaxed text-red-400 transition-colors hover:bg-red-950/50";

export function JobsPanel({ onJobsChanged }: { onJobsChanged?: () => void }) {
  const [jobs, setJobs] = useState<JobRow[]>([]);
  const [msg, setMsg] = useState("");

  const refresh = useCallback(() => {
    fetchJobs()
      .then((d) => {
        setJobs((d as { jobs: JobRow[] }).jobs || []);
        setMsg("");
      })
      .catch((e: Error) => setMsg(e.message));
  }, []);

  useEffect(() => {
    refresh();
  }, [refresh]);

  useEffect(() => {
    const id = setInterval(refresh, 8000);
    return () => clearInterval(id);
  }, [refresh]);

  const onSubmit = async (ev: FormEvent<HTMLFormElement>) => {
    ev.preventDefault();
    setMsg("");
    const fd = new FormData(ev.currentTarget);
    const pr = ((fd.get("preferred_regions") as string) || "")
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);
    const cpu = parseInt(String(fd.get("cpu")), 10);
    const durationMinutes = parseInt(String(fd.get("duration_minutes")), 10);
    const workload = String(fd.get("workload") || "light");

    const body: Record<string, unknown> = {
      name: fd.get("name") as string,
      type: fd.get("type") as string,
      resources: {
        cpu,
        ram_mb: parseInt(String(fd.get("ram_mb")), 10),
        disk_mb: parseInt(String(fd.get("disk_mb")), 10) || 0,
      },
      duration_minutes: durationMinutes,
      constraints: pr.length ? { preferred_regions: pr } : undefined,
    };

    if (workload === "stress") {
      const nCpu = Math.min(Math.max(Number.isFinite(cpu) ? cpu : 1, 1), 4);
      const sec = Math.max(30, (Number.isFinite(durationMinutes) ? durationMinutes : 10) * 60);
      body.container_image = "polinux/stress";
      body.container_command = ["stress", "--cpu", String(nCpu), "--timeout", `${sec}s`];
    }

    try {
      const data = (await createJob(body)) as { job_id: string; recommended_region: string };
      setMsg(`Создано, job_id: ${data.job_id} → ${data.recommended_region}`);
      refresh();
      onJobsChanged?.();
    } catch (e) {
      setMsg((e as Error).message);
    }
  };

  const onDelete = async (id: string) => {
    if (!confirm("Удалить задачу из БД?")) return;
    try {
      await deleteJob(id);
      refresh();
      onJobsChanged?.();
    } catch (e) {
      alert((e as Error).message);
    }
  };

  return (
    <motion.section
      className="mb-12 scroll-mt-8"
      id="api-jobs"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="mb-5">
        <h2 className="mb-1 text-xl font-semibold tracking-[-0.02em] text-fg">Задачи в базе</h2>
        <p className="m-0 max-w-[52ch] text-[0.95rem] leading-relaxed text-muted">
          Создание и учёт через REST; исполнение в Docker при запуске сервера с <code className="rounded-md border border-border bg-black px-1.5 py-0.5">--executor</code>.
        </p>
      </div>

      <div className="mb-5 rounded-lg border border-border bg-surface p-5">
        <h3 className="mb-4 flex flex-wrap items-center gap-3 text-base font-semibold tracking-[-0.02em] text-fg">Новая задача</h3>
        <form className="grid grid-cols-[repeat(auto-fill,minmax(160px,1fr))] gap-x-4 gap-y-3.5" onSubmit={onSubmit}>
          <label className={labelCls}>
            name
            <input name="name" required defaultValue="Web demo job" className={inputCls} />
          </label>
          <label className={labelCls}>
            type
            <select name="type" defaultValue="batch" className={inputCls}>
              <option value="batch">batch</option>
              <option value="realtime">realtime</option>
            </select>
          </label>
          <label className={labelCls}>
            CPU
            <input name="cpu" type="number" min={1} defaultValue={1} className={inputCls} />
          </label>
          <label className={labelCls}>
            RAM MB
            <input name="ram_mb" type="number" min={1} defaultValue={512} className={inputCls} />
          </label>
          <label className={labelCls}>
            disk MB
            <input name="disk_mb" type="number" min={0} defaultValue={1024} className={inputCls} />
          </label>
          <label className={labelCls}>
            duration (min)
            <input name="duration_minutes" type="number" min={1} defaultValue={10} className={inputCls} />
          </label>
          <label className={`${labelCls} md:col-span-2`}>
            preferred_regions (через запятую)
            <input name="preferred_regions" placeholder="DE, NO" className={inputCls} />
          </label>
          <label className={labelCls}>
            workload
            <select name="workload" defaultValue="light" className={inputCls}>
              <option value="light">light (sleep)</option>
              <option value="stress">stress (CPU)</option>
            </select>
          </label>
          <div className="flex flex-wrap items-center gap-2 md:col-span-2">
            <button type="submit" className={btnPrimary}>
              Создать
            </button>
            <span
              className={`text-sm leading-relaxed text-muted ${msg && !msg.includes("Создано") ? "text-red-400" : ""}`}
            >
              {msg}
            </span>
          </div>
        </form>
      </div>

      <div className="mb-5 rounded-lg border border-border bg-surface p-5">
        <h3 className="mb-4 flex flex-wrap items-center gap-3 text-base font-semibold tracking-[-0.02em] text-fg">
          Очередь:{" "}
          <span className="inline-block rounded-md border border-border bg-black px-2 py-0.5 text-xs text-fg">{jobs.length}</span>
          <button type="button" className={btnSm} onClick={refresh}>
            Обновить
          </button>
        </h3>
        <div className="overflow-x-auto">
          <table className="w-full border-collapse text-[0.85rem] leading-relaxed">
            <thead>
              <tr>
                <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">ID / имя</th>
                <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Статус</th>
                <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Регион</th>
                <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">CO₂</th>
                <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Образ</th>
                <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted" />
              </tr>
            </thead>
            <tbody>
              {jobs.map((j) => (
                <tr key={j.id} className="transition-colors hover:bg-accent">
                  <td className="border-b border-border py-2.5 pl-0 pr-2 align-top">
                    <span className="font-mono text-[0.8rem] text-fg">{(j.id || "").slice(0, 8)}…</span>
                    <div className="text-[0.78rem] text-muted">{j.name}</div>
                  </td>
                  <td className="border-b border-border py-2.5 pl-0 pr-2 align-top">
                    <span className="inline-block rounded-md border border-border bg-black px-2 py-0.5 text-xs text-fg">{j.status}</span>
                  </td>
                  <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{j.scheduled_region || "—"}</td>
                  <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{fmtNum(j.carbon_intensity)}</td>
                  <td className="max-w-[180px] overflow-hidden text-ellipsis whitespace-nowrap border-b border-border py-2.5 pl-0 pr-2 text-fg" title={j.container_image}>
                    {j.container_image || "—"}
                  </td>
                  <td className="border-b border-border py-2.5 pl-0 pr-2 text-right whitespace-nowrap">
                    <button type="button" className={btnDanger} onClick={() => onDelete(j.id)}>
                      Удалить
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </motion.section>
  );
}
