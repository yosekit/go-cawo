import { FormEvent, useCallback, useEffect, useState } from "react";
import { motion } from "framer-motion";
import type { JobRow } from "../types";
import { createJob, deleteJob, fetchJobs } from "../api";

function fmtNum(n: number | null | undefined) {
  if (n === null || n === undefined || Number.isNaN(n)) return "—";
  return Number(n).toLocaleString("ru-RU", { maximumFractionDigits: 2 });
}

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
    const body = {
      name: fd.get("name") as string,
      type: fd.get("type") as string,
      resources: {
        cpu: parseInt(String(fd.get("cpu")), 10),
        ram_mb: parseInt(String(fd.get("ram_mb")), 10),
        disk_mb: parseInt(String(fd.get("disk_mb")), 10) || 0,
      },
      duration_minutes: parseInt(String(fd.get("duration_minutes")), 10),
      constraints: pr.length ? { preferred_regions: pr } : undefined,
    };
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
      className="section"
      id="api-jobs"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="section-head">
        <h2 className="section-title">Задачи в базе</h2>
        <p className="section-purpose">
          Создание и учёт через REST; исполнение в Docker при запуске сервера с <code>--executor</code>.
        </p>
      </div>

      <div className="panel">
        <h3 className="panel-title">Новая задача</h3>
        <form className="form-grid" onSubmit={onSubmit}>
          <label>
            name
            <input name="name" required defaultValue="Web demo job" />
          </label>
          <label>
            type
            <select name="type" defaultValue="batch">
              <option value="batch">batch</option>
              <option value="realtime">realtime</option>
            </select>
          </label>
          <label>
            CPU
            <input name="cpu" type="number" min={1} defaultValue={1} />
          </label>
          <label>
            RAM MB
            <input name="ram_mb" type="number" min={1} defaultValue={512} />
          </label>
          <label>
            disk MB
            <input name="disk_mb" type="number" min={0} defaultValue={1024} />
          </label>
          <label>
            duration (min)
            <input name="duration_minutes" type="number" min={1} defaultValue={10} />
          </label>
          <label className="span-2">
            preferred_regions (через запятую)
            <input name="preferred_regions" placeholder="DE, NO" />
          </label>
          <div className="span-2">
            <button type="submit" className="btn btn-primary">
              Создать
            </button>
            <span className={`form-msg ${msg.includes("Создано") ? "" : msg ? "err" : ""}`}>{msg}</span>
          </div>
        </form>
      </div>

      <div className="panel">
        <h3 className="panel-title">
          Очередь: <span className="badge">{jobs.length}</span>
          <button type="button" className="btn btn-sm" onClick={refresh}>
            Обновить
          </button>
        </h3>
        <div className="table-scroll">
          <table className="data-table">
            <thead>
              <tr>
                <th>ID / имя</th>
                <th>Статус</th>
                <th>Регион</th>
                <th>CO₂</th>
                <th>Образ</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {jobs.map((j) => (
                <tr key={j.id}>
                  <td>
                    <span className="mono">{(j.id || "").slice(0, 8)}…</span>
                    <div className="cell-sub">{j.name}</div>
                  </td>
                  <td>
                    <span className="badge">{j.status}</span>
                  </td>
                  <td>{j.scheduled_region || "—"}</td>
                  <td>{fmtNum(j.carbon_intensity)}</td>
                  <td className="cell-clip" title={j.container_image}>
                    {j.container_image || "—"}
                  </td>
                  <td className="actions">
                    <button type="button" className="btn btn-sm btn-danger" onClick={() => onDelete(j.id)}>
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
