export interface Stats {
  total_jobs: number;
  active_jobs: number;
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
}

export interface PodRow {
  name: string;
  phase: string;
  region: string;
  pod_ip: string;
  container_image: string;
}
