import { FormEvent, useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { fetchRecommendations } from "../api";
import type { RecommendResponse, RecommendationRegion } from "../types";

function fmtNum(n: number | null | undefined) {
  if (n === null || n === undefined || Number.isNaN(n)) return "—";
  return Number(n).toLocaleString("ru-RU", { maximumFractionDigits: 2 });
}

export function RecommendPanel() {
  const [msg, setMsg] = useState("");
  const [best, setBest] = useState<Record<string, unknown> | null>(null);
  const [alts, setAlts] = useState<RecommendationRegion[]>([]);
  const [show, setShow] = useState(false);

  const onSubmit = async (ev: FormEvent<HTMLFormElement>) => {
    ev.preventDefault();
    setMsg("");
    const fd = new FormData(ev.currentTarget);
    const pr = ((fd.get("preferred_regions") as string) || "")
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);
    const strat = ((fd.get("scheduling_strategy") as string) || "").trim();
    const body: Record<string, unknown> = {
      resources: {
        cpu: parseInt(String(fd.get("cpu")), 10),
        ram_mb: parseInt(String(fd.get("ram_mb")), 10),
        disk_mb: parseInt(String(fd.get("disk_mb")), 10) || 0,
      },
      duration_minutes: parseInt(String(fd.get("duration_minutes")), 10),
      constraints: pr.length ? { preferred_regions: pr } : undefined,
    };
    if (strat) body.scheduling_strategy = strat;
    try {
      const data = (await fetchRecommendations(body)) as RecommendResponse;
      setBest((data.best_region as Record<string, unknown>) || null);
      setAlts(data.alternatives || []);
      setShow(true);
    } catch (e) {
      setMsg((e as Error).message);
    }
  };

  return (
    <motion.section
      className="section"
      id="recommend"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="section-head">
        <h2 className="section-title">Подбор региона</h2>
        <p className="section-purpose">
          Запрос без записи в БД. Режим <code>--mock</code> даёт тестовые интенсивности.
        </p>
      </div>

      <div className="panel">
        <form className="form-grid" onSubmit={onSubmit}>
          <label>
            CPU
            <input name="cpu" type="number" min={1} defaultValue={2} />
          </label>
          <label>
            RAM MB
            <input name="ram_mb" type="number" min={1} defaultValue={4096} />
          </label>
          <label>
            disk MB
            <input name="disk_mb" type="number" min={0} defaultValue={1024} />
          </label>
          <label>
            duration (min)
            <input name="duration_minutes" type="number" min={1} defaultValue={120} />
          </label>
          <label className="span-2">
            кандидатные регионы
            <input name="preferred_regions" placeholder="DE, FR, NO" />
          </label>
          <label>
            strategy
            <select name="scheduling_strategy" defaultValue="">
              <option value="">greenest (по умолчанию)</option>
              <option value="balanced">balanced</option>
              <option value="cheapest">cheapest</option>
              <option value="fastest">fastest</option>
            </select>
          </label>
          <div className="span-2">
            <button type="submit" className="btn btn-primary">
              Запросить рекомендации
            </button>
            <span className={`form-msg ${msg ? "err" : ""}`}>{msg}</span>
          </div>
        </form>
      </div>

      <AnimatePresence>
        {show && (
          <motion.div
            className="panel"
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: "auto" }}
            exit={{ opacity: 0, height: 0 }}
            transition={{ duration: 0.35 }}
          >
            <h3 className="panel-title">Лучший регион</h3>
            <pre className="log-pre">{best ? JSON.stringify(best, null, 2) : "(нет)"}</pre>
            <h3 className="panel-title">Альтернативы</h3>
            <div className="table-scroll">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>#</th>
                    <th>Регион</th>
                    <th>gCO₂/kWh</th>
                    <th>Est. CO₂ kg</th>
                    <th>Причина</th>
                  </tr>
                </thead>
                <tbody>
                  {alts.map((a) => (
                    <tr key={a.rank}>
                      <td>{a.rank}</td>
                      <td>{a.region}</td>
                      <td>{fmtNum(a.carbon_intensity)}</td>
                      <td>{fmtNum(a.estimated_co2_kg)}</td>
                      <td>{a.reason || ""}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </motion.section>
  );
}
