import { useCallback, useEffect, useState } from "react";
import { motion } from "framer-motion";
import { RefreshCw, Radio } from "lucide-react";
import type { CAWOJobRow, K8sMeta, PodRow } from "../types";
import { fetchCawoJobs, fetchPodLogs, fetchPods, k8sMeta } from "../api";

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
const btn =
  "inline-flex items-center justify-center gap-2 rounded-md border border-border border-t border-t-white/10 bg-gradient-to-b from-white/[0.08] to-white/[0.02] px-4 py-2 text-sm font-medium leading-relaxed text-fg transition-colors hover:bg-accent";
const btnSm =
  "inline-flex items-center justify-center rounded-md border border-border border-t border-t-white/10 bg-gradient-to-b from-white/[0.08] to-white/[0.02] px-2.5 py-1.5 text-xs font-medium leading-relaxed text-fg transition-colors hover:bg-accent disabled:pointer-events-none disabled:opacity-40";

const badgeBase = "inline-block rounded-md border px-2 py-0.5 text-xs font-medium leading-relaxed";

export function K8sPanel() {
  const [meta, setMeta] = useState<K8sMeta | null>(null);
  const [ns, setNs] = useState("cawo");
  const [nsTouched, setNsTouched] = useState(false);
  const [cawoJobs, setCawoJobs] = useState<CAWOJobRow[]>([]);
  const [pods, setPods] = useState<PodRow[]>([]);
  const [logText, setLogText] = useState("");
  const [activeLogPod, setActiveLogPod] = useState<string | null>(null);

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

  const onLogs = async (pod: string) => {
    if (!pod || pod === "—") return;
    setActiveLogPod(pod);
    setLogText("…");
    try {
      const data = await fetchPodLogs(pod, ns.trim() || "cawo");
      setLogText(data.log || "");
    } catch (e) {
      setLogText((e as Error).message);
    }
  };

  if (!meta) {
    return (
      <div className="flex h-full">
        <div className="flex-1 p-1">
          <p className="text-sm text-muted">…</p>
        </div>
      </div>
    );
  }

  if (!meta.enabled) {
    return (
      <div className="flex h-full">
        <div className="flex-1 space-y-6 overflow-y-auto">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight text-fg">Kubernetes</h1>
            <p className="mt-1 text-sm text-muted">Workloads and logs</p>
          </div>
          <div className="rounded-xl border border-border bg-surface p-8 text-center">
            <p className="text-sm text-muted">Cluster integration is off</p>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="flex h-full">
      <div className="flex-1 space-y-6 overflow-y-auto">
        <motion.div initial={{ opacity: 0, y: -8 }} animate={{ opacity: 1, y: 0 }} className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight text-fg">Kubernetes</h1>
            <p className="mt-1 text-sm text-muted">Workloads and logs</p>
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <div
              className="flex items-center gap-2 text-sm"
              title={meta.cluster_version ? `API ${meta.cluster_version}` : undefined}
            >
              {meta.connected ? (
                <>
                  <span className="status-dot online" />
                  <span className="text-muted-fg">Live</span>
                </>
              ) : (
                <>
                  <span className="status-dot offline" />
                  <span className="text-muted-fg">Offline</span>
                </>
              )}
            </div>
            {meta.cluster_version ? (
              <span className="rounded-md border border-border bg-black px-2 py-1 font-mono text-xs text-muted">{meta.cluster_version}</span>
            ) : null}
          </div>
        </motion.div>

        <div className="flex flex-wrap items-center gap-3 rounded-xl border border-border bg-surface p-4">
          <label className="inline-flex items-center gap-2 text-xs font-medium uppercase tracking-wide text-muted">
            Namespace
            <input
              className={`w-36 ${inputCls}`}
              value={ns}
              onChange={(e) => {
                setNs(e.target.value);
                setNsTouched(true);
              }}
            />
          </label>
          <button type="button" className={btn} onClick={() => void refreshLists()} disabled={!meta.connected}>
            <RefreshCw className="h-4 w-4 opacity-80" />
            Refresh
          </button>
        </div>

        <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
          <div className="rounded-xl border border-border bg-surface p-5">
            <div className="mb-4 flex items-center justify-between gap-2">
              <h2 className="text-base font-semibold tracking-tight text-fg">CAWOJob</h2>
              <span className={`${badgeBase} border-border bg-black text-fg`}>{cawoJobs.length}</span>
            </div>
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-[0.85rem] leading-relaxed">
                <thead>
                  <tr>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Name</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Phase</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Region</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Pod</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Image</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-right font-medium text-muted" />
                  </tr>
                </thead>
                <tbody>
                  {cawoJobs.length === 0 ? (
                    <tr>
                      <td colSpan={6} className="py-8 text-center text-sm text-muted">
                        No resources
                      </td>
                    </tr>
                  ) : (
                    cawoJobs.map((j) => (
                      <tr key={j.name} className="transition-colors hover:bg-white/[0.03]">
                        <td className="border-b border-border py-2.5 pl-0 pr-2 align-top">
                          <div className="font-medium text-fg">{j.name}</div>
                          <div className="text-[0.78rem] text-muted">{j.spec_name}</div>
                          {j.app_job_id ? (
                            <div className="mt-0.5 font-mono text-[0.72rem] text-muted/80" title={j.app_job_id}>
                              {j.app_job_id.slice(0, 8)}…
                            </div>
                          ) : null}
                        </td>
                        <td className="border-b border-border py-2.5 pl-0 pr-2 align-top">
                          <span className={`${badgeBase} border ${phaseClass(j.phase)}`}>{j.phase || "—"}</span>
                        </td>
                        <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{j.scheduled_region || "—"}</td>
                        <td className="border-b border-border py-2.5 pl-0 pr-2 font-mono text-[0.8rem] text-fg">{j.pod_name || "—"}</td>
                        <td
                          className="max-w-[160px] overflow-hidden text-ellipsis whitespace-nowrap border-b border-border py-2.5 pl-0 pr-2 text-fg"
                          title={j.container_image}
                        >
                          {j.container_image}
                        </td>
                        <td className="border-b border-border py-2.5 pl-0 pr-2 text-right">
                          <button
                            type="button"
                            className={btnSm}
                            disabled={!j.pod_name || j.pod_name === "—"}
                            onClick={() => void onLogs(j.pod_name)}
                          >
                            Logs
                          </button>
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </div>

          <div className="rounded-xl border border-border bg-surface p-5">
            <div className="mb-4 flex items-center justify-between gap-2">
              <h2 className="text-base font-semibold tracking-tight text-fg">Pods</h2>
              <span className={`${badgeBase} border-border bg-black text-fg`}>{pods.length}</span>
            </div>
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-[0.85rem] leading-relaxed">
                <thead>
                  <tr>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Name</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Phase</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Region</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">IP</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-left font-medium text-muted">Image</th>
                    <th className="border-b border-border py-2.5 pl-0 pr-2 text-right font-medium text-muted" />
                  </tr>
                </thead>
                <tbody>
                  {pods.length === 0 ? (
                    <tr>
                      <td colSpan={6} className="py-8 text-center text-sm text-muted">
                        No resources
                      </td>
                    </tr>
                  ) : (
                    pods.map((p) => (
                      <tr key={p.name} className="transition-colors hover:bg-white/[0.03]">
                        <td className="border-b border-border py-2.5 pl-0 pr-2 font-mono text-[0.8rem] text-fg">{p.name}</td>
                        <td className="border-b border-border py-2.5 pl-0 pr-2">
                          <span className={`${badgeBase} border ${phaseClass(p.phase)}`}>{p.phase || "—"}</span>
                        </td>
                        <td className="border-b border-border py-2.5 pl-0 pr-2 text-fg">{p.region || "—"}</td>
                        <td className="border-b border-border py-2.5 pl-0 pr-2 font-mono text-fg">{p.pod_ip || "—"}</td>
                        <td
                          className="max-w-[160px] overflow-hidden text-ellipsis whitespace-nowrap border-b border-border py-2.5 pl-0 pr-2 text-fg"
                          title={p.container_image}
                        >
                          {p.container_image || "—"}
                        </td>
                        <td className="border-b border-border py-2.5 pl-0 pr-2 text-right">
                          <button type="button" className={btnSm} onClick={() => void onLogs(p.name)}>
                            Logs
                          </button>
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <div className="rounded-xl border border-border bg-surface p-5">
          <div className="mb-3 flex items-center gap-2">
            <Radio className="h-4 w-4 text-muted" aria-hidden />
            <h2 className="text-base font-semibold tracking-tight text-fg">Logs</h2>
            {activeLogPod ? (
              <span className="ml-auto font-mono text-xs text-muted">{activeLogPod}</span>
            ) : null}
          </div>
          <pre className="m-0 max-h-[min(50vh,420px)] min-h-[120px] overflow-auto whitespace-pre-wrap break-words rounded-lg border border-border bg-black p-4 font-mono text-[0.78rem] leading-relaxed text-fg/90">
            {logText || (activeLogPod ? "" : "—")}
          </pre>
        </div>
      </div>
    </div>
  );
}
