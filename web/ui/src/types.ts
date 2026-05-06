// ============================================
// CAWO Dashboard Types
// ============================================

// Region & Server Types
export interface Region {
  id: string;
  name: string;
  country: string;
  countryCode: string;
  coordinates: { lat: number; lng: number };
  status: 'online' | 'offline' | 'degraded';
  carbonIntensity: number; // gCO2/kWh
  latency: number; // ms
  cost: number; // relative cost 0-100
  activeJobs: number;
  capacity: number;
  energySource: string;
}

export interface ServerConnection {
  from: string;
  to: string;
  latency: number;
  bandwidth: number;
  active: boolean;
}

// Job Types
export type JobStatus = 'pending' | 'scheduled' | 'running' | 'completed' | 'failed' | 'cancelled';
export type JobPriority = 'low' | 'medium' | 'high' | 'critical';

export interface Job {
  id: string;
  name: string;
  status: JobStatus;
  priority: JobPriority;
  region: string;
  carbonIntensity: number;
  co2Saved: number;
  startedAt: string;
  completedAt?: string;
  duration?: number;
  progress: number;
  containerImage: string;
  cpuUsage: number;
  memoryUsage: number;
  logs?: LogEntry[];
}

// Log Types
export type LogLevel = 'debug' | 'info' | 'warn' | 'error';

export interface LogEntry {
  id: string;
  timestamp: string;
  level: LogLevel;
  message: string;
  source: string;
  jobId?: string;
  region?: string;
  metadata?: Record<string, unknown>;
}

// Metrics Types
export interface MetricPoint {
  timestamp: string;
  value: number;
}

export interface MetricSeries {
  name: string;
  data: MetricPoint[];
  color?: string;
}

export interface DashboardMetrics {
  totalJobs: number;
  activeJobs: number;
  completedJobs: number;
  failedJobs: number;
  totalCO2Saved: number;
  avgCarbonIntensity: number;
  avgLatency: number;
  uptime: number;
  carbonHistory: MetricPoint[];
  jobsHistory: MetricPoint[];
}

// Auto-Selector Types
export interface SelectorWeights {
  carbon: number; // 0-100
  latency: number; // 0-100
  cost: number; // 0-100
}

export interface RegionRecommendation {
  region: Region;
  score: number;
  carbonScore: number;
  latencyScore: number;
  costScore: number;
  reasoning: string;
}

// Analytics Types
export interface AnalyticsData {
  carbonByRegion: { region: string; value: number }[];
  jobsByStatus: { status: string; count: number }[];
  carbonTrend: MetricPoint[];
  costSavings: number;
  efficiencyScore: number;
}

// Navigation
export type NavSection = 'dashboard' | 'regions' | 'jobs' | 'logs' | 'analytics' | 'k8s';

// Legacy types for API compatibility
export interface Stats {
  total_jobs: number;
  active_jobs: number;
  completed_jobs?: number;
  failed_jobs?: number;
  total_co2_saved_kg: number;
  avg_carbon_intensity: number;
  jobs_by_region: Record<string, number>;
  carbon_by_region: Record<string, number>;
}

export interface JobRow {
  id: string;
  name: string;
  status: string;
  scheduled_region?: string;
  carbon_intensity?: number;
  container_image?: string;
}

export interface ListJobsResponse {
  jobs: JobRow[];
  total: number;
}

export interface CreateJobResponse {
  job_id: string;
  recommended_region: string;
  message?: string;
  error?: string;
  cawo_job_name?: string;
  kubernetes_synced?: boolean;
}

export interface RecommendationRegion {
  rank: number;
  region: string;
  carbon_intensity: number;
  estimated_co2_kg: number;
  reason?: string;
}

export interface RecommendResponse {
  best_region?: Record<string, unknown>;
  alternatives?: RecommendationRegion[];
  error?: string;
  message?: string;
}

export interface K8sMeta {
  enabled: boolean;
  namespace?: string;
  connected: boolean;
  cluster_version?: string;
  error?: string;
}

export interface CAWOJobRow {
  name: string;
  phase: string;
  scheduled_region: string;
  pod_name: string;
  container_image: string;
  spec_name: string;
  /** UUID задачи из POST /api/v1/jobs, если CAWOJob создан из вкладки Jobs */
  app_job_id?: string;
}

export interface PodRow {
  name: string;
  phase: string;
  region: string;
  pod_ip: string;
  container_image: string;
}
