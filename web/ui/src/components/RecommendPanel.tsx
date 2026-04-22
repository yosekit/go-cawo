import { FormEvent, useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { fetchRecommendations } from "../api";
import type { RecommendResponse, RecommendationRegion } from "../types";

function fmtNum(n: number | null | undefined) {
  if (n === null || n === undefined || Number.isNaN(n)) return "—";
  return Number(n).toLocaleString("ru-RU", { maximumFractionDigits: 2 });
}

const inputCls =
  "w-full rounded-md border border-border bg-black px-2.5 py-2 text-sm leading-relaxed text-fg focus:border-zinc-600 focus:outline-none focus:ring-0";
const labelCls = "flex flex-col gap-1.5 text-[0.8rem] leading-relaxed text-muted";
const btnPrimary =
  "inline-flex items-center justify-center rounded-md border border-border border-t border-t-white/15 bg-gradient-to-b from-zinc-700 to-zinc-950 px-4 py-2 text-sm font-semibold leading-relaxed text-fg transition-colors hover:bg-accent hover:from-accent hover:to-accent";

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
      className="mb-12 scroll-mt-8"
      id="recommend"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="mb-5">
        <h2 className="mb-1 text-xl font-semibold tracking-[-0.02em] text-fg">Подбор региона</h2>
        <p className="m-0 text-[0.95rem] leading-relaxed text-muted">
          Запрос без записи в БД. Режим <code className="rounded-md border border-border bg-black px-1.5 py-0.5 text-fg">--mock</code> даёт тестовые интенсивности.
        </p>
      </div>

      <div className="mb-5 rounded-lg border border-border bg-surface p-5">
        <form className="grid grid-cols-[repeat(auto-fill,minmax(160px,1fr))] gap-x-4 gap-y-3.5" onSubmit={onSubmit}>
          <label className={labelCls}>
            CPU
            <input name="cpu" type="number" min={1} defaultValue={2} className={inputCls} />
          </label>
          <label className={labelCls}>
            RAM MB
            <input name="ram_mb" type="number" min={1} defaultValue={4096} className={inputCls} />
          </label>
          <label className={labelCls}>
            disk MB
            <input name="disk_mb" type="number" min={0} defaultValue={1024} className={inputCls} />
          </label>
          <label className={labelCls}>
            duration (min)
            <input name="duration_minutes" type="number" min={1} defaultValue={120} className={inputCls} />
          </label>
          <label className={`${labelCls} md:col-span-2`}>
            кандидатные регионы
            <input name="preferred_regions" placeholder="DE, FR, NO" className={inputCls} />
          </label>
          <label className={labelCls}>
            strategy
            <select name="scheduling_strategy" defaultValue="" className={inputCls}>
              <option value="">greenest (по умолчанию)</option>
              <option value="balanced">balanced</option>
              <option value="cheapest">cheapest</option>
              <option value="fastest">fastest</option>
            </select>
          </label>
          <div className="flex flex-wrap items-center gap-2 md:col-span-2">
            <button type="submit" className={btnPrimary}>
              Запросить рекомендации
            </button>
            <span className={`text-sm leading-relaxed ${msg ? "text-red-400" : "text-muted"}`}>{msg}</span>
          </div>
        </form>
      </div>

      <AnimatePresence>
        {show && (
          <motion.div
            className="overflow-hidden rounded-lg border border-border bg-surface p-5"
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: "auto" }}
            exit={{ opacity: 0, height: 0 }}
            transition={{ duration: 0.35 }}
          >
            <h3 className="mb-3 text-base font-semibold tracking-[-0.02em] text-fg">Лучший регион</h3>
            <pre className="mb-6 mt-0 max-h-[360px] overflow-auto whitespace-pre-wrap break-words rounded-lg border border-border bg-black p-4 font-mono text-[0.78rem] leading-relaxed text-fg">
              {best ? JSON.stringify(best, null, 2) : "(нет)"}
            </pre>
            <h3 className="mb-4 text-base font-semibold tracking-[-0.02em] text-fg">Альтернативы</h3>
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-[0.85rem] leading-relaxed">
                <thead>
                  <tr>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">#</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Регион</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">gCO₂/kWh</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Est. CO₂ kg</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Причина</th>
                  </tr>
                </thead>
                <tbody>
                  {alts.map((a) => (
                    <tr key={a.rank} className="transition-colors hover:bg-accent">
                      <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{a.rank}</td>
                      <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{a.region}</td>
                      <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{fmtNum(a.carbon_intensity)}</td>
                      <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{fmtNum(a.estimated_co2_kg)}</td>
                      <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{a.reason || ""}</td>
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
