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
  if (p === "running" || p === "scheduled") return "phase-run";
  if (p === "succeeded" || p === "completed") return "phase-ok";
  if (p === "failed") return "phase-bad";
  if (p === "pending") return "phase-wait";
  return "";
}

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
      <section className="section" id="k8s-wrap">
        <p className="section-purpose">Проверка API…</p>
      </section>
    );
  }

  if (!meta.enabled) {
    return (
      <motion.section
        className="section"
        id="k8s-wrap"
        initial={{ opacity: 0, y: 20 }}
        whileInView={{ opacity: 1, y: 0 }}
        viewport={{ once: true }}
        transition={{ duration: 0.45 }}
      >
        <div className="section-head">
          <h2 className="section-title">Kubernetes</h2>
        </div>
        <div className="panel k8s-disabled-note">
          <p>
            Включите <code>--k8s</code> или <code>CAWO_K8S_ENABLED=true</code>; при необходимости задайте{" "}
            <code>CAWO_K8S_NAMESPACE</code>, <code>CAWO_KUBECONFIG</code>.
          </p>
        </div>
      </motion.section>
    );
  }

  return (
    <motion.section
      className="section"
      id="k8s-wrap"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="section-head">
        <h2 className="section-title">Kubernetes</h2>
        <p className="section-purpose">
          namespace: {meta.namespace || "—"}
          {meta.cluster_version ? ` · API кластера: ${meta.cluster_version}` : ""} · REST /api/v1/k8s/*
        </p>
      </div>

      <div className="panel k8s-toolbar">
        <label className="inline-label">
          namespace
          <input
            className="input-sm"
            value={ns}
            onChange={(e) => {
              setNs(e.target.value);
              setNsTouched(true);
            }}
          />
        </label>
        <button type="button" className="btn" onClick={() => void refreshLists()}>
          Обновить
        </button>
        <span className={`k8s-conn ${meta.connected ? "ok" : "err"}`}>
          {meta.connected ? "подключено к API" : `нет связи: ${meta.error || ""}`}
        </span>
      </div>

      <div className="panel">
        <h3 className="panel-title">Создать CAWOJob</h3>
        <form className="form-grid" onSubmit={(e) => void onCreate(e)}>
          <label>
            metadata name
            <input name="meta_name" required placeholder="my-job-1" pattern="[a-z0-9]([-a-z0-9]*[a-z0-9])?" />
          </label>
          <label>
            spec name
            <input name="spec_name" required placeholder="Training" />
          </label>
          <label>
            type
            <select name="type" defaultValue="batch">
              <option value="batch">batch</option>
              <option value="realtime">realtime</option>
            </select>
          </label>
          <label>
            container image
            <input name="image" required defaultValue="busybox:1.36" />
          </label>
          <label>
            CPU (cores)
            <input name="cpu" type="number" min={1} defaultValue={1} />
          </label>
          <label>
            RAM (Mi)
            <input name="ram" type="number" min={1} defaultValue={512} />
          </label>
          <label>
            duration (min)
            <input name="duration" type="number" min={1} defaultValue={5} />
          </label>
          <label className="span-2">
            preferred regions
            <input name="regions" placeholder="DE, FR" />
          </label>
          <label className="span-2">
            command (JSON array)
            <input name="command" placeholder='["sh","-c","echo hi && sleep 30"]' />
          </label>
          <div className="span-2">
            <button type="submit" className="btn btn-primary" disabled={!meta.connected}>
              Создать в кластере
            </button>
            <span className="form-msg">{formMsg}</span>
          </div>
        </form>
      </div>

      <div className="grid-two">
        <div className="panel">
          <h3 className="panel-title">
            CAWOJob <span className="badge">{cawoJobs.length}</span>
          </h3>
          <div className="table-scroll">
            <table className="data-table">
              <thead>
                <tr>
                  <th>Имя</th>
                  <th>Фаза</th>
                  <th>Регион</th>
                  <th>Pod</th>
                  <th>Образ</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {cawoJobs.map((j) => (
                  <tr key={j.name}>
                    <td>
                      <strong>{j.name}</strong>
                      <div className="cell-sub">{j.spec_name}</div>
                    </td>
                    <td>
                      <span className={`badge phase ${phaseClass(j.phase)}`}>{j.phase || "—"}</span>
                    </td>
                    <td>{j.scheduled_region || "—"}</td>
                    <td className="mono">{j.pod_name || "—"}</td>
                    <td className="cell-clip" title={j.container_image}>
                      {j.container_image}
                    </td>
                    <td className="actions">
                      <button type="button" className="btn btn-sm" onClick={() => void onLogs(j.pod_name)}>
                        Логи Pod
                      </button>{" "}
                      <button type="button" className="btn btn-sm btn-danger" onClick={() => void onDelJob(j.name)}>
                        Удалить
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
        <div className="panel">
          <h3 className="panel-title">
            Pod (app=cawo) <span className="badge">{pods.length}</span>
          </h3>
          <div className="table-scroll">
            <table className="data-table">
              <thead>
                <tr>
                  <th>Pod</th>
                  <th>Фаза</th>
                  <th>Регион</th>
                  <th>IP</th>
                  <th>Образ</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {pods.map((p) => (
                  <tr key={p.name}>
                    <td className="mono">{p.name}</td>
                    <td>
                      <span className={`badge phase ${phaseClass(p.phase)}`}>{p.phase || "—"}</span>
                    </td>
                    <td>{p.region || "—"}</td>
                    <td>{p.pod_ip || "—"}</td>
                    <td className="cell-clip" title={p.container_image}>
                      {p.container_image || "—"}
                    </td>
                    <td>
                      <button type="button" className="btn btn-sm" onClick={() => void onLogs(p.name)}>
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

      <div className="panel">
        <h3 className="panel-title">Логи</h3>
        <p className="section-purpose">{logHint}</p>
        <pre className="log-pre">{logText}</pre>
      </div>
    </motion.section>
  );
}
