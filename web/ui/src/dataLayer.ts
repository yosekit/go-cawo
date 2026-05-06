import { useCallback, useEffect, useMemo, useState } from "react";
import {
  fetchCawoJobs,
  fetchJobs,
  fetchPods,
  fetchStats,
  k8sMeta,
} from "./api";
import { mockConnections, mockRegions } from "./mockData";
import type {
  AnalyticsData,
  CAWOJobRow,
  DashboardMetrics,
  Job,
  JobPriority,
  JobRow,
  JobStatus,
  K8sMeta,
  PodRow,
  Region,
  Stats,
} from "./types";

const REGION_BY_CODE = new Map(mockRegions.map((r) => [r.countryCode.toUpperCase(), r]));
const JOB_PRIORITIES: JobPriority[] = ["low", "medium", "high", "critical"];

function parseStatus(status: string): JobStatus {
  const value = status.toLowerCase();
  if (value === "scheduled" || value === "running" || value === "completed" || value === "failed" || value === "cancelled") {
    return value;
  }
  return "pending";
}

function pickPriority(seed: string): JobPriority {
  const idx = Math.abs(
    seed.split("").reduce((acc, ch) => acc + ch.charCodeAt(0), 0),
  ) % JOB_PRIORITIES.length;
  return JOB_PRIORITIES[idx];
}

export function mapJobRowToUI(row: JobRow): Job {
  const status = parseStatus(row.status);
  return {
    id: row.id,
    name: row.name,
    status,
    priority: pickPriority(row.id),
    region: row.scheduled_region?.toLowerCase() || "unknown",
    carbonIntensity: row.carbon_intensity || 0,
    co2Saved: 0,
    startedAt: new Date().toISOString(),
    progress: status === "running" ? 55 : status === "completed" ? 100 : status === "scheduled" ? 5 : 0,
    containerImage: row.container_image || "n/a",
    cpuUsage: status === "running" ? 45 : 0,
    memoryUsage: status === "running" ? 52 : 0,
  };
}

function regionFromCode(code: string, jobsCount: number, carbonIntensity: number): Region {
  const key = code.toUpperCase();
  const base = REGION_BY_CODE.get(key);
  if (base) {
    return {
      ...base,
      activeJobs: jobsCount,
      carbonIntensity: Math.round(carbonIntensity || base.carbonIntensity),
    };
  }
  return {
    id: key.toLowerCase(),
    name: key,
    country: key,
    countryCode: key,
    coordinates: { lat: 0, lng: 0 },
    status: "online",
    carbonIntensity: Math.round(carbonIntensity || 0),
    latency: 50,
    cost: 50,
    activeJobs: jobsCount,
    capacity: Math.max(20, jobsCount + 5),
    energySource: "Mixed",
  };
}

function buildRegions(stats: Stats | null): Region[] {
  if (!stats) return mockRegions;
  const jobEntries = Object.entries(stats.jobs_by_region || {});
  if (jobEntries.length === 0) return mockRegions;
  const carbon = stats.carbon_by_region || {};
  return jobEntries
    .map(([code, count]) => regionFromCode(code, Number(count || 0), Number(carbon[code] || 0)))
    .sort((a, b) => a.carbonIntensity - b.carbonIntensity);
}

export function useStatsData(intervalMs = 7000) {
  const [stats, setStats] = useState<Stats | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const data = (await fetchStats()) as Stats;
      setStats(data);
      setError(null);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
    const id = setInterval(() => void load(), intervalMs);
    return () => clearInterval(id);
  }, [intervalMs, load]);

  return { stats, loading, error, refresh: load };
}

export function useJobsData(intervalMs = 8000) {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const data = (await fetchJobs(100, 0)) as { jobs: JobRow[] };
      setJobs((data.jobs || []).map(mapJobRowToUI));
      setError(null);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
    const id = setInterval(() => void load(), intervalMs);
    return () => clearInterval(id);
  }, [intervalMs, load]);

  return { jobs, loading, error, refresh: load };
}

export function useDashboardData() {
  const statsState = useStatsData();
  const jobsState = useJobsData();

  const metrics = useMemo<DashboardMetrics>(() => {
    const stats = statsState.stats;
    if (!stats) {
      return {
        totalJobs: jobsState.jobs.length,
        activeJobs: jobsState.jobs.filter((j) => j.status === "running").length,
        completedJobs: jobsState.jobs.filter((j) => j.status === "completed").length,
        failedJobs: jobsState.jobs.filter((j) => j.status === "failed").length,
        totalCO2Saved: 0,
        avgCarbonIntensity: 0,
        avgLatency: 0,
        uptime: 0,
        carbonHistory: [],
        jobsHistory: [],
      };
    }
    return {
      totalJobs: stats.total_jobs,
      activeJobs: stats.active_jobs,
      completedJobs: stats.completed_jobs ?? 0,
      failedJobs: stats.failed_jobs ?? 0,
      totalCO2Saved: stats.total_co2_saved_kg,
      avgCarbonIntensity: stats.avg_carbon_intensity,
      avgLatency: 0,
      uptime: 99.9,
      carbonHistory: [],
      jobsHistory: [],
    };
  }, [jobsState.jobs, statsState.stats]);

  const regions = useMemo(() => buildRegions(statsState.stats), [statsState.stats]);
  return {
    metrics,
    regions,
    connections: mockConnections,
    loading: statsState.loading || jobsState.loading,
    error: statsState.error || jobsState.error,
    refresh: async () => {
      await Promise.all([statsState.refresh(), jobsState.refresh()]);
    },
  };
}

export function useAnalyticsData(): { analytics: AnalyticsData; loading: boolean; error: string | null } {
  const { stats, loading, error } = useStatsData();

  const analytics = useMemo<AnalyticsData>(() => {
    if (!stats) {
      return {
        carbonByRegion: [],
        jobsByStatus: [],
        carbonTrend: [],
        costSavings: 0,
        efficiencyScore: 0,
      };
    }

    return {
      carbonByRegion: Object.entries(stats.carbon_by_region || {}).map(([region, value]) => ({
        region,
        value,
      })),
      jobsByStatus: [
        { status: "completed", count: stats.completed_jobs || 0 },
        { status: "running", count: stats.active_jobs || 0 },
        { status: "failed", count: stats.failed_jobs || 0 },
        {
          status: "pending",
          count: Math.max(
            0,
            (stats.total_jobs || 0) -
              (stats.completed_jobs || 0) -
              (stats.active_jobs || 0) -
              (stats.failed_jobs || 0),
          ),
        },
      ],
      carbonTrend: Object.entries(stats.carbon_by_region || {}).map(([, value], idx) => ({
        timestamp: new Date(Date.now() - (idx + 1) * 86400000).toISOString(),
        value,
      })),
      costSavings: Math.round((stats.total_co2_saved_kg || 0) * 7),
      efficiencyScore:
        stats.total_jobs > 0
          ? Math.round((((stats.completed_jobs || 0) + (stats.active_jobs || 0)) / stats.total_jobs) * 100)
          : 0,
    };
  }, [stats]);

  return { analytics, loading, error };
}

export function useK8sData(namespace: string) {
  const [meta, setMeta] = useState<K8sMeta | null>(null);
  const [jobs, setJobs] = useState<CAWOJobRow[]>([]);
  const [pods, setPods] = useState<PodRow[]>([]);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const metaRes = (await k8sMeta()) as K8sMeta;
      setMeta(metaRes);
      if (!metaRes.enabled || !metaRes.connected) return;
      const [jobsRes, podsRes] = await Promise.all([
        fetchCawoJobs(namespace),
        fetchPods(namespace),
      ]);
      setJobs(((jobsRes as { items?: CAWOJobRow[] }).items || []).filter((j) => Boolean(j.name)));
      setPods(((podsRes as { items?: PodRow[] }).items || []).filter((p) => Boolean(p.name)));
      setError(null);
    } catch (err) {
      setError((err as Error).message);
    }
  }, [namespace]);

  useEffect(() => {
    void load();
    const id = setInterval(() => void load(), 7000);
    return () => clearInterval(id);
  }, [load]);

  return { meta, jobs, pods, error, refresh: load };
}
