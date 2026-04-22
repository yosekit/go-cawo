import { FormEvent, useCallback, useEffect, useState } from "react";
import { motion } from "framer-motion";
import type { CAWOJobRow, K8sMeta, PodRow } from "../types";
import {
  createCawoJob,
  deleteCawoJob,
  fetchCawoJobs,
  fetchPodLogs,
  fetchPods,
  k8sMeta,
} from "../api";

function phaseClass(ph: string) {
  const p = (ph || "").toLowerCase();
  if (p === "running" || p === "scheduled")
    return "border-emerald-500/25 bg-emerald-500/10 text-emerald-400";
  if (p === "succeeded" || p === "completed") return "border-green-500/25 bg-green-500/10 text-green-400";
  if (p === "failed") return "border-red-500/25 bg-red-500/10 text-red-400";
  if (p === "pending") return "border-amber-500/25 bg-amber-500/10 text-amber-400";
  return "border-border bg-black text-muted";
}

const inputCls =
  "w-full rounded-md border border-border bg-black px-2.5 py-2 text-sm leading-relaxed text-fg focus:border-zinc-600 focus:outline-none focus:ring-0";
const labelCls = "flex flex-col gap-1.5 text-[0.8rem] leading-relaxed text-muted";
const btn =
  "inline-flex items-center justify-center rounded-md border border-border border-t border-t-white/10 bg-gradient-to-b from-white/[0.08] to-white/[0.02] px-4 py-2 text-sm font-medium leading-relaxed text-fg transition-colors hover:bg-accent";
const btnPrimary =
  "inline-flex items-center justify-center rounded-md border border-border border-t border-t-white/15 bg-gradient-to-b from-zinc-700 to-zinc-950 px-4 py-2 text-sm font-semibold leading-relaxed text-fg transition-colors hover:bg-accent hover:from-accent hover:to-accent disabled:cursor-not-allowed disabled:opacity-50";
const btnSm =
  "inline-flex items-center justify-center rounded-md border border-border border-t border-t-white/10 bg-gradient-to-b from-white/[0.08] to-white/[0.02] px-2.5 py-1.5 text-xs font-medium leading-relaxed text-fg transition-colors hover:bg-accent";
const btnDanger =
  "inline-flex items-center justify-center rounded-md border border-red-900/40 border-t border-t-red-400/20 bg-gradient-to-b from-red-950/40 to-red-950/10 px-2.5 py-1.5 text-xs font-medium leading-relaxed text-red-400 transition-colors hover:bg-red-950/50";

const badgeBase = "inline-block rounded-md border px-2 py-0.5 text-xs font-medium leading-relaxed";

export function K8sPanel() {
  const [meta, setMeta] = useState<K8sMeta | null>(null);
  const [ns, setNs] = useState("cawo");
  const [nsTouched, setNsTouched] = useState(false);
  const [cawoJobs, setCawoJobs] = useState<CAWOJobRow[]>([]);
  const [pods, setPods] = useState<PodRow[]>([]);
  const [logText, setLogText] = useState("");
  const [logHint, setLogHint] = useState("Выберите Pod → Логи");
  const [formMsg, setFormMsg] = useState("");

  const refreshMeta = useCallback(async () => {
    try {
      const m = (await k8sMeta()) as K8sMeta;
      setMeta(m);
      if (m.namespace && !nsTouched) setNs(m.namespace);
    } catch {
      setMeta({ enabled: false, connected: false });
    }
  }, [nsTouched]);

  const refreshLists = useCallback(async () => {
    if (!meta?.enabled || !meta.connected) return;
    const namespace = ns.trim() || "cawo";
    try {
      const [cj, p] = await Promise.all([fetchCawoJobs(namespace), fetchPods(namespace)]);
      setCawoJobs((cj as { items?: CAWOJobRow[] }).items || []);
      setPods((p as { items?: PodRow[] }).items || []);
    } catch (e) {
      console.error(e);
    }
  }, [meta, ns]);

  useEffect(() => {
    refreshMeta();
  }, [refreshMeta]);

  useEffect(() => {
    refreshLists();
  }, [refreshLists]);

  useEffect(() => {
    const id = setInterval(() => {
      refreshMeta();
      refreshLists();
    }, 4000);
    return () => clearInterval(id);
  }, [refreshMeta, refreshLists]);

  const onCreate = async (ev: FormEvent<HTMLFormElement>) => {
    ev.preventDefault();
    setFormMsg("");
    const fd = new FormData(ev.currentTarget);
    let cmd: string[] | undefined;
    const cmdRaw = ((fd.get("command") as string) || "").trim();
    if (cmdRaw) {
      try {
        cmd = JSON.parse(cmdRaw) as string[];
      } catch {
        setFormMsg("command: невалидный JSON");
        return;
      }
    }
    const regions = ((fd.get("regions") as string) || "")
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean);
    const body = {
      metadata_name: fd.get("meta_name") as string,
      spec: {
        name: fd.get("spec_name") as string,
        type: fd.get("type") as string,
        containerImage: fd.get("image") as string,
        durationMinutes: parseInt(String(fd.get("duration")), 10),
        resources: {
          cpu: parseInt(String(fd.get("cpu")), 10),
          ramMB: parseInt(String(fd.get("ram")), 10),
        },
        constraints: regions.length ? { preferredRegions: regions } : undefined,
        command: cmd,
      },
    };
    try {
      const data = (await createCawoJob(body, ns.trim() || "cawo")) as { name?: string };
      setFormMsg(`Создано: ${data.name || ""}`);
      ev.currentTarget.reset();
      refreshLists();
    } catch (e) {
      setFormMsg((e as Error).message);
    }
  };

  const onLogs = async (pod: string) => {
    setLogHint(`Pod: ${pod} (tail 500)`);
    setLogText("Загрузка…");
    try {
      const data = await fetchPodLogs(pod, ns.trim() || "cawo");
      setLogText(data.log || "(пусто)");
    } catch (e) {
      setLogText(`Ошибка: ${(e as Error).message}`);
    }
  };

  const onDelJob = async (name: string) => {
    if (!confirm(`Удалить CAWOJob «${name}»?`)) return;
    try {
      await deleteCawoJob(name, ns.trim() || "cawo");
      refreshLists();
    } catch (e) {
      alert((e as Error).message);
    }
  };

  if (!meta) {
    return (
      <section className="mb-12 scroll-mt-8" id="k8s-wrap">
        <p className="text-[0.95rem] leading-relaxed text-muted">Проверка API…</p>
      </section>
    );
  }

  if (!meta.enabled) {
    return (
      <motion.section
        className="mb-12 scroll-mt-8"
        id="k8s-wrap"
        initial={{ opacity: 0, y: 20 }}
        whileInView={{ opacity: 1, y: 0 }}
        viewport={{ once: true }}
        transition={{ duration: 0.45 }}
      >
        <div className="mb-5">
          <h2 className="mb-1 text-xl font-semibold tracking-[-0.02em] text-fg">Kubernetes</h2>
        </div>
        <div className="rounded-lg border border-border bg-surface p-5 text-[0.95rem] leading-relaxed text-muted">
          <p>
            Включите <code className="rounded-md border border-border bg-black px-1.5 py-0.5 text-fg">--k8s</code> или{" "}
            <code className="rounded-md border border-border bg-black px-1.5 py-0.5 text-fg">CAWO_K8S_ENABLED=true</code>; при необходимости задайте{" "}
            <code className="rounded-md border border-border bg-black px-1.5 py-0.5 text-fg">CAWO_K8S_NAMESPACE</code>,{" "}
            <code className="rounded-md border border-border bg-black px-1.5 py-0.5 text-fg">CAWO_KUBECONFIG</code>.
          </p>
        </div>
      </motion.section>
    );
  }

  return (
    <motion.section
      className="mb-12 scroll-mt-8"
      id="k8s-wrap"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="mb-5">
        <h2 className="mb-1 text-xl font-semibold tracking-[-0.02em] text-fg">Kubernetes</h2>
        <p className="m-0 text-[0.95rem] leading-relaxed text-muted">
          namespace: {meta.namespace || "—"}
          {meta.cluster_version ? ` · API кластера: ${meta.cluster_version}` : ""} · REST /api/v1/k8s/*
        </p>
      </div>

      <div className="mb-5 flex flex-wrap items-center gap-3 rounded-lg border border-border bg-surface p-5">
        <label className="inline-flex flex-row items-center gap-2 text-[0.8rem] text-muted">
          namespace
          <input
            className={`w-32 ${inputCls}`}
            value={ns}
            onChange={(e) => {
              setNs(e.target.value);
              setNsTouched(true);
            }}
          />
        </label>
        <button type="button" className={btn} onClick={() => void refreshLists()}>
          Обновить
        </button>
        <span className={`text-sm ${meta.connected ? "text-green-400" : "text-red-400"}`}>
          {meta.connected ? "подключено к API" : `нет связи: ${meta.error || ""}`}
        </span>
      </div>

      <div className="mb-5 rounded-lg border border-border bg-surface p-5">
        <h3 className="mb-4 text-base font-semibold tracking-[-0.02em] text-fg">Создать CAWOJob</h3>
        <form className="grid grid-cols-[repeat(auto-fill,minmax(160px,1fr))] gap-x-4 gap-y-3.5" onSubmit={(e) => void onCreate(e)}>
          <label className={labelCls}>
            metadata name
            <input name="meta_name" required placeholder="my-job-1" pattern="[a-z0-9]([-a-z0-9]*[a-z0-9])?" className={inputCls} />
          </label>
          <label className={labelCls}>
            spec name
            <input name="spec_name" required placeholder="Training" className={inputCls} />
          </label>
          <label className={labelCls}>
            type
            <select name="type" defaultValue="batch" className={inputCls}>
              <option value="batch">batch</option>
              <option value="realtime">realtime</option>
            </select>
          </label>
          <label className={labelCls}>
            container image
            <input name="image" required defaultValue="busybox:1.36" className={inputCls} />
          </label>
          <label className={labelCls}>
            CPU (cores)
            <input name="cpu" type="number" min={1} defaultValue={1} className={inputCls} />
          </label>
          <label className={labelCls}>
            RAM (Mi)
            <input name="ram" type="number" min={1} defaultValue={512} className={inputCls} />
          </label>
          <label className={labelCls}>
            duration (min)
            <input name="duration" type="number" min={1} defaultValue={5} className={inputCls} />
          </label>
          <label className={`${labelCls} md:col-span-2`}>
            preferred regions
            <input name="regions" placeholder="DE, FR" className={inputCls} />
          </label>
          <label className={`${labelCls} md:col-span-2`}>
            command (JSON array)
            <input name="command" placeholder='["sh","-c","echo hi && sleep 30"]' className={inputCls} />
          </label>
          <div className="flex flex-wrap items-center gap-2 md:col-span-2">
            <button type="submit" className={btnPrimary} disabled={!meta.connected}>
              Создать в кластере
            </button>
            <span className="text-sm leading-relaxed text-muted">{formMsg}</span>
          </div>
        </form>
      </div>

      <div className="mb-5 grid grid-cols-[repeat(auto-fit,minmax(340px,1fr))] gap-5">
        <div className="rounded-lg border border-border bg-surface p-5">
          <h3 className="mb-4 flex flex-wrap items-center gap-3 text-base font-semibold tracking-[-0.02em] text-fg">
            CAWOJob{" "}
            <span className={`${badgeBase} border-border bg-black text-fg`}>{cawoJobs.length}</span>
          </h3>
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[0.85rem] leading-relaxed">
              <thead>
                <tr>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Имя</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Фаза</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Регион</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Pod</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Образ</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted" />
                </tr>
              </thead>
              <tbody>
                {cawoJobs.map((j) => (
                  <tr key={j.name} className="transition-colors hover:bg-accent">
                    <td className="border-b border-border py-2.5 pl-0 pr-2 align-top">
                      <strong className="text-fg">{j.name}</strong>
                      <div className="text-[0.78rem] text-muted">{j.spec_name}</div>
                    </td>
                    <td className="border-b border-border py-2.5 pl-0 pr-2 align-top">
                      <span className={`${badgeBase} border ${phaseClass(j.phase)}`}>{j.phase || "—"}</span>
                    </td>
                    <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{j.scheduled_region || "—"}</td>
                    <td className="border-b border-border py-2.5 pl-0 pr-2 font-mono text-[0.8rem] text-fg">{j.pod_name || "—"}</td>
                    <td className="max-w-[180px] overflow-hidden text-ellipsis whitespace-nowrap border-b border-border py-2.5 pl-0 pr-2 text-fg" title={j.container_image}>
                      {j.container_image}
                    </td>
                    <td className="border-b border-border py-2.5 pl-0 pr-2 text-right whitespace-nowrap">
                      <button type="button" className={btnSm} onClick={() => void onLogs(j.pod_name)}>
                        Логи Pod
                      </button>{" "}
                      <button type="button" className={btnDanger} onClick={() => void onDelJob(j.name)}>
                        Удалить
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
        <div className="rounded-lg border border-border bg-surface p-5">
          <h3 className="mb-4 flex flex-wrap items-center gap-3 text-base font-semibold tracking-[-0.02em] text-fg">
            Pod (app=cawo) <span className={`${badgeBase} border-border bg-black text-fg`}>{pods.length}</span>
          </h3>
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-[0.85rem] leading-relaxed">
              <thead>
                <tr>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Pod</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Фаза</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Регион</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">IP</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Образ</th>
                  <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted" />
                </tr>
              </thead>
              <tbody>
                {pods.map((p) => (
                  <tr key={p.name} className="transition-colors hover:bg-accent">
                    <td className="border-b border-border py-2.5 pl-0 pr-2 font-mono text-[0.8rem] text-fg">{p.name}</td>
                    <td className="border-b border-border py-2.5 pl-0 pr-2">
                      <span className={`${badgeBase} border ${phaseClass(p.phase)}`}>{p.phase || "—"}</span>
                    </td>
                    <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{p.region || "—"}</td>
                    <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{p.pod_ip || "—"}</td>
                    <td className="max-w-[180px] overflow-hidden text-ellipsis whitespace-nowrap border-b border-border py-2.5 pl-0 pr-2 text-fg" title={p.container_image}>
                      {p.container_image || "—"}
                    </td>
                    <td className="border-b border-border py-2.5 pl-0 pr-2">
                      <button type="button" className={btnSm} onClick={() => void onLogs(p.name)}>
                        Логи
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <div className="rounded-lg border border-border bg-surface p-5">
        <h3 className="mb-3 text-base font-semibold tracking-[-0.02em] text-fg">Логи</h3>
        <p className="mb-3 text-[0.95rem] leading-relaxed text-muted">{logHint}</p>
        <pre className="m-0 max-h-[360px] overflow-auto whitespace-pre-wrap break-words rounded-lg border border-border bg-black p-4 font-mono text-[0.78rem] leading-relaxed text-fg">{logText}</pre>
      </div>
    </motion.section>
  );
}
