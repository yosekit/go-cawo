function demoKeyHeader(): Record<string, string> {
  const k = typeof import.meta.env.VITE_DEMO_API_KEY === "string" ? import.meta.env.VITE_DEMO_API_KEY.trim() : "";
  if (!k) return {};
  return { "X-Cawo-Demo-Key": k };
}

function mergeInit(init?: RequestInit): RequestInit {
  const h = new Headers(init?.headers ?? undefined);
  for (const [key, val] of Object.entries(demoKeyHeader())) {
    if (!h.has(key)) h.set(key, val);
  }
  return { ...init, headers: h };
}

async function parseErr(res: Response): Promise<string> {
  try {
    const j = (await res.json()) as { message?: string; error?: string };
    return j.message || j.error || res.statusText;
  } catch {
    return res.statusText;
  }
}

export async function fetchStats() {
  const res = await fetch("/api/v1/stats", mergeInit());
  if (!res.ok) throw new Error(await parseErr(res));
  return res.json();
}

export async function fetchJobs(limit = 50, offset = 0) {
  const res = await fetch(`/api/v1/jobs?limit=${limit}&offset=${offset}`, mergeInit());
  if (!res.ok) throw new Error(await parseErr(res));
  return res.json();
}

export async function createJob(body: object) {
  const res = await fetch(
    "/api/v1/jobs",
    mergeInit({
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  );
  const data = await res.json();
  if (!res.ok) throw new Error((data as { message?: string }).message || (data as { error?: string }).error);
  return data;
}

export async function deleteJob(id: string) {
  const res = await fetch(`/api/v1/jobs/${encodeURIComponent(id)}`, mergeInit({ method: "DELETE" }));
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error((data as { message?: string }).message || (data as { error?: string }).error);
  return data;
}

export async function fetchRecommendations(body: object) {
  const res = await fetch(
    "/api/v1/recommendations",
    mergeInit({
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  );
  const data = await res.json();
  if (!res.ok) throw new Error((data as { message?: string }).message || (data as { error?: string }).error);
  return data;
}

export async function fetchMetricsSample() {
  const res = await fetch("/metrics", mergeInit());
  if (!res.ok) throw new Error(res.statusText);
  const text = await res.text();
  const lines = text.split("\n").filter((l) => l && !l.startsWith("#"));
  return lines.slice(0, 80).join("\n") + (lines.length > 80 ? `\n… ещё строк: ${lines.length - 80}` : "");
}

export async function k8sMeta() {
  const res = await fetch("/api/v1/k8s/meta", mergeInit());
  return res.json();
}

export async function fetchCawoJobs(ns: string) {
  const res = await fetch(`/api/v1/k8s/cawojobs?namespace=${encodeURIComponent(ns)}`, mergeInit());
  return res.json();
}

export async function fetchPods(ns: string) {
  const res = await fetch(`/api/v1/k8s/pods?namespace=${encodeURIComponent(ns)}`, mergeInit());
  return res.json();
}

export async function deleteCawoJob(name: string, ns: string) {
  const res = await fetch(
    `/api/v1/k8s/cawojobs/${encodeURIComponent(name)}?namespace=${encodeURIComponent(ns)}`,
    mergeInit({ method: "DELETE" }),
  );
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error((data as { message?: string }).message || (data as { error?: string }).error);
}

export async function fetchPodLogs(pod: string, ns: string) {
  const res = await fetch(
    `/api/v1/k8s/pods/${encodeURIComponent(pod)}/logs?namespace=${encodeURIComponent(ns)}&tail=500`,
    mergeInit(),
  );
  const data = await res.json();
  if (!res.ok) throw new Error((data as { message?: string }).message || (data as { error?: string }).error);
  return data as { log?: string };
}

export async function createCawoJob(body: object, ns: string) {
  const res = await fetch(
    `/api/v1/k8s/cawojobs?namespace=${encodeURIComponent(ns)}`,
    mergeInit({
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  );
  const data = await res.json();
  if (!res.ok) throw new Error((data as { message?: string }).message || (data as { error?: string }).error);
  return data;
}
