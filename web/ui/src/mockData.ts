import type { Region, ServerConnection, Job, LogEntry, DashboardMetrics, AnalyticsData } from './types';

// ============================================
// Mock Regions Data
// ============================================

export const mockRegions: Region[] = [
  {
    id: 'de-fra',
    name: 'Frankfurt',
    country: 'Germany',
    countryCode: 'DE',
    coordinates: { lat: 50.1109, lng: 8.6821 },
    status: 'online',
    carbonIntensity: 385,
    latency: 12,
    cost: 65,
    activeJobs: 24,
    capacity: 100,
    energySource: 'Mixed (45% renewable)',
  },
  {
    id: 'no-osl',
    name: 'Oslo',
    country: 'Norway',
    countryCode: 'NO',
    coordinates: { lat: 59.9139, lng: 10.7522 },
    status: 'online',
    carbonIntensity: 28,
    latency: 35,
    cost: 72,
    activeJobs: 47,
    capacity: 80,
    energySource: 'Hydro (98% renewable)',
  },
  {
    id: 'fr-par',
    name: 'Paris',
    country: 'France',
    countryCode: 'FR',
    coordinates: { lat: 48.8566, lng: 2.3522 },
    status: 'online',
    carbonIntensity: 56,
    latency: 18,
    cost: 58,
    activeJobs: 31,
    capacity: 120,
    energySource: 'Nuclear (75% low-carbon)',
  },
  {
    id: 'us-east',
    name: 'Virginia',
    country: 'United States',
    countryCode: 'US',
    coordinates: { lat: 37.4316, lng: -78.6569 },
    status: 'online',
    carbonIntensity: 415,
    latency: 85,
    cost: 45,
    activeJobs: 156,
    capacity: 500,
    energySource: 'Mixed (32% renewable)',
  },
  {
    id: 'us-west',
    name: 'Oregon',
    country: 'United States',
    countryCode: 'US',
    coordinates: { lat: 43.8041, lng: -120.5542 },
    status: 'degraded',
    carbonIntensity: 142,
    latency: 92,
    cost: 52,
    activeJobs: 89,
    capacity: 300,
    energySource: 'Hydro (68% renewable)',
  },
  {
    id: 'se-sto',
    name: 'Stockholm',
    country: 'Sweden',
    countryCode: 'SE',
    coordinates: { lat: 59.3293, lng: 18.0686 },
    status: 'online',
    carbonIntensity: 41,
    latency: 38,
    cost: 68,
    activeJobs: 28,
    capacity: 60,
    energySource: 'Nuclear + Hydro (95% low-carbon)',
  },
  {
    id: 'gb-lon',
    name: 'London',
    country: 'United Kingdom',
    countryCode: 'GB',
    coordinates: { lat: 51.5074, lng: -0.1278 },
    status: 'online',
    carbonIntensity: 225,
    latency: 22,
    cost: 62,
    activeJobs: 67,
    capacity: 150,
    energySource: 'Mixed (52% renewable)',
  },
  {
    id: 'nl-ams',
    name: 'Amsterdam',
    country: 'Netherlands',
    countryCode: 'NL',
    coordinates: { lat: 52.3676, lng: 4.9041 },
    status: 'online',
    carbonIntensity: 328,
    latency: 15,
    cost: 60,
    activeJobs: 42,
    capacity: 90,
    energySource: 'Mixed (38% renewable)',
  },
];

export const mockConnections: ServerConnection[] = [
  { from: 'de-fra', to: 'fr-par', latency: 8, bandwidth: 100, active: true },
  { from: 'de-fra', to: 'nl-ams', latency: 6, bandwidth: 100, active: true },
  { from: 'no-osl', to: 'se-sto', latency: 12, bandwidth: 80, active: true },
  { from: 'fr-par', to: 'gb-lon', latency: 10, bandwidth: 100, active: true },
  { from: 'us-east', to: 'us-west', latency: 65, bandwidth: 200, active: true },
  { from: 'us-east', to: 'gb-lon', latency: 75, bandwidth: 150, active: true },
  { from: 'de-fra', to: 'gb-lon', latency: 14, bandwidth: 100, active: true },
  { from: 'se-sto', to: 'de-fra', latency: 25, bandwidth: 80, active: false },
];

// ============================================
// Mock Jobs Data
// ============================================

export const mockJobs: Job[] = [
  {
    id: 'job-001',
    name: 'ml-training-resnet50',
    status: 'running',
    priority: 'high',
    region: 'no-osl',
    carbonIntensity: 28,
    co2Saved: 12.4,
    startedAt: '2026-04-22T08:30:00Z',
    progress: 67,
    containerImage: 'pytorch/pytorch:2.2-cuda12.1',
    cpuUsage: 85,
    memoryUsage: 72,
  },
  {
    id: 'job-002',
    name: 'data-pipeline-etl',
    status: 'running',
    priority: 'medium',
    region: 'fr-par',
    carbonIntensity: 56,
    co2Saved: 8.2,
    startedAt: '2026-04-22T09:15:00Z',
    progress: 34,
    containerImage: 'apache/spark:3.5.0',
    cpuUsage: 45,
    memoryUsage: 58,
  },
  {
    id: 'job-003',
    name: 'video-transcoding-batch',
    status: 'completed',
    priority: 'low',
    region: 'no-osl',
    carbonIntensity: 28,
    co2Saved: 24.8,
    startedAt: '2026-04-22T06:00:00Z',
    completedAt: '2026-04-22T10:30:00Z',
    duration: 16200,
    progress: 100,
    containerImage: 'ffmpeg:6.1',
    cpuUsage: 0,
    memoryUsage: 0,
  },
  {
    id: 'job-004',
    name: 'llm-inference-gpt4',
    status: 'running',
    priority: 'critical',
    region: 'se-sto',
    carbonIntensity: 41,
    co2Saved: 15.6,
    startedAt: '2026-04-22T07:45:00Z',
    progress: 82,
    containerImage: 'vllm/vllm:0.4.0',
    cpuUsage: 92,
    memoryUsage: 88,
  },
  {
    id: 'job-005',
    name: 'backup-daily-prod',
    status: 'pending',
    priority: 'medium',
    region: 'fr-par',
    carbonIntensity: 56,
    co2Saved: 0,
    startedAt: '2026-04-22T11:00:00Z',
    progress: 0,
    containerImage: 'restic/restic:0.16',
    cpuUsage: 0,
    memoryUsage: 0,
  },
  {
    id: 'job-006',
    name: 'ci-build-main',
    status: 'failed',
    priority: 'high',
    region: 'de-fra',
    carbonIntensity: 385,
    co2Saved: 0,
    startedAt: '2026-04-22T09:45:00Z',
    completedAt: '2026-04-22T09:52:00Z',
    duration: 420,
    progress: 45,
    containerImage: 'node:20-alpine',
    cpuUsage: 0,
    memoryUsage: 0,
  },
  {
    id: 'job-007',
    name: 'image-classification',
    status: 'running',
    priority: 'medium',
    region: 'no-osl',
    carbonIntensity: 28,
    co2Saved: 6.3,
    startedAt: '2026-04-22T10:15:00Z',
    progress: 23,
    containerImage: 'tensorflow/tensorflow:2.15-gpu',
    cpuUsage: 78,
    memoryUsage: 65,
  },
  {
    id: 'job-008',
    name: 'web-scraper-hourly',
    status: 'completed',
    priority: 'low',
    region: 'fr-par',
    carbonIntensity: 56,
    co2Saved: 2.1,
    startedAt: '2026-04-22T10:00:00Z',
    completedAt: '2026-04-22T10:08:00Z',
    duration: 480,
    progress: 100,
    containerImage: 'scrapy:2.11',
    cpuUsage: 0,
    memoryUsage: 0,
  },
];

// ============================================
// Mock Logs Data
// ============================================

export const mockLogs: LogEntry[] = [
  {
    id: 'log-001',
    timestamp: '2026-04-22T10:45:32.123Z',
    level: 'info',
    message: 'Job ml-training-resnet50 checkpoint saved at epoch 45/100',
    source: 'scheduler',
    jobId: 'job-001',
    region: 'no-osl',
  },
  {
    id: 'log-002',
    timestamp: '2026-04-22T10:45:28.456Z',
    level: 'info',
    message: 'Carbon intensity updated for region NO: 28 gCO2/kWh',
    source: 'carbon-api',
    region: 'no-osl',
  },
  {
    id: 'log-003',
    timestamp: '2026-04-22T10:45:15.789Z',
    level: 'warn',
    message: 'High memory usage detected on us-west cluster (89%)',
    source: 'monitor',
    region: 'us-west',
  },
  {
    id: 'log-004',
    timestamp: '2026-04-22T10:44:58.012Z',
    level: 'error',
    message: 'Job ci-build-main failed: npm ERR! code ELIFECYCLE',
    source: 'executor',
    jobId: 'job-006',
    region: 'de-fra',
  },
  {
    id: 'log-005',
    timestamp: '2026-04-22T10:44:42.345Z',
    level: 'info',
    message: 'Auto-scaling triggered for fr-par region (+2 nodes)',
    source: 'autoscaler',
    region: 'fr-par',
  },
  {
    id: 'log-006',
    timestamp: '2026-04-22T10:44:30.678Z',
    level: 'debug',
    message: 'Health check passed for all 8 regions',
    source: 'health',
  },
  {
    id: 'log-007',
    timestamp: '2026-04-22T10:44:15.901Z',
    level: 'info',
    message: 'New job queued: backup-daily-prod (priority: medium)',
    source: 'scheduler',
    jobId: 'job-005',
  },
  {
    id: 'log-008',
    timestamp: '2026-04-22T10:43:58.234Z',
    level: 'info',
    message: 'Region recommendation: NO selected (score: 94.2)',
    source: 'optimizer',
    region: 'no-osl',
  },
  {
    id: 'log-009',
    timestamp: '2026-04-22T10:43:42.567Z',
    level: 'warn',
    message: 'Latency spike detected on transatlantic link (us-east -> gb-lon)',
    source: 'network',
  },
  {
    id: 'log-010',
    timestamp: '2026-04-22T10:43:28.890Z',
    level: 'info',
    message: 'Job video-transcoding-batch completed successfully',
    source: 'executor',
    jobId: 'job-003',
    region: 'no-osl',
  },
  {
    id: 'log-011',
    timestamp: '2026-04-22T10:43:15.123Z',
    level: 'debug',
    message: 'Prometheus metrics exported (1,247 series)',
    source: 'metrics',
  },
  {
    id: 'log-012',
    timestamp: '2026-04-22T10:42:58.456Z',
    level: 'info',
    message: 'Carbon savings milestone: 500 kg CO2 avoided this month',
    source: 'analytics',
  },
];

// ============================================
// Mock Dashboard Metrics
// ============================================

export const mockDashboardMetrics: DashboardMetrics = {
  totalJobs: 1247,
  activeJobs: 5,
  completedJobs: 1198,
  failedJobs: 44,
  totalCO2Saved: 847.5,
  avgCarbonIntensity: 78,
  avgLatency: 34,
  uptime: 99.95,
  carbonHistory: Array.from({ length: 24 }, (_, i) => ({
    timestamp: new Date(Date.now() - (23 - i) * 3600000).toISOString(),
    value: 28 + Math.random() * 50,
  })),
  jobsHistory: Array.from({ length: 24 }, (_, i) => ({
    timestamp: new Date(Date.now() - (23 - i) * 3600000).toISOString(),
    value: Math.floor(40 + Math.random() * 30),
  })),
};

// ============================================
// Mock Analytics Data
// ============================================

export const mockAnalyticsData: AnalyticsData = {
  carbonByRegion: [
    { region: 'Norway', value: 312.4 },
    { region: 'France', value: 186.2 },
    { region: 'Sweden', value: 145.8 },
    { region: 'UK', value: 98.3 },
    { region: 'Germany', value: 62.1 },
    { region: 'US East', value: 28.4 },
    { region: 'Netherlands', value: 14.3 },
  ],
  jobsByStatus: [
    { status: 'completed', count: 1198 },
    { status: 'running', count: 5 },
    { status: 'pending', count: 1 },
    { status: 'failed', count: 44 },
  ],
  carbonTrend: Array.from({ length: 30 }, (_, i) => ({
    timestamp: new Date(Date.now() - (29 - i) * 86400000).toISOString(),
    value: 20 + Math.random() * 30 + i * 0.5,
  })),
  costSavings: 12847,
  efficiencyScore: 94.2,
};

// ============================================
// Helper Functions
// ============================================

export function getRegionById(id: string): Region | undefined {
  return mockRegions.find(r => r.id === id);
}

export function getJobsByRegion(regionId: string): Job[] {
  return mockJobs.filter(j => j.region === regionId);
}

export function getLogsByJobId(jobId: string): LogEntry[] {
  return mockLogs.filter(l => l.jobId === jobId);
}

export function formatCO2(kg: number): string {
  if (kg >= 1000) {
    return `${(kg / 1000).toFixed(1)}t`;
  }
  return `${kg.toFixed(1)}kg`;
}

export function formatDuration(seconds: number): string {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  if (hours > 0) {
    return `${hours}h ${minutes}m`;
  }
  return `${minutes}m`;
}

export function getStatusColor(status: string): string {
  switch (status) {
    case 'online':
    case 'running':
    case 'completed':
      return 'accent';
    case 'degraded':
    case 'pending':
      return 'warning';
    case 'offline':
    case 'failed':
    case 'cancelled':
      return 'danger';
    default:
      return 'muted';
  }
}
