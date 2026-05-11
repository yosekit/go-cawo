import { type FormEvent, useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { 
  Plus, 
  Search, 
  Filter, 
  Play, 
  Pause, 
  Square, 
  RefreshCw,
  ChevronDown,
  Cpu,
  HardDrive,
  MoreVertical,
  X
} from 'lucide-react';
import type { Job, JobStatus, JobPriority } from '../types';
import { formatDuration, formatCO2 } from '../mockData';
import { createJob, deleteJob } from '../api';
import { useDashboardData, useJobsData } from '../dataLayer';

const statusConfig: Record<JobStatus, { label: string; class: string }> = {
  pending: { label: 'Pending', class: 'badge-muted' },
  scheduled: { label: 'Scheduled', class: 'badge-info' },
  running: { label: 'Running', class: 'badge-info' },
  completed: { label: 'Completed', class: 'badge-success' },
  failed: { label: 'Failed', class: 'badge-danger' },
  cancelled: { label: 'Cancelled', class: 'badge-muted' },
};

const priorityConfig: Record<JobPriority, { label: string; class: string }> = {
  low: { label: 'Low', class: 'text-muted' },
  medium: { label: 'Medium', class: 'text-muted-fg' },
  high: { label: 'High', class: 'text-warning' },
  critical: { label: 'Critical', class: 'text-danger' },
};

interface JobRowProps {
  job: Job;
  onSelect: (job: Job) => void;
  isSelected: boolean;
}

function JobRow({ job, onSelect, isSelected }: JobRowProps) {
  const status = statusConfig[job.status];
  const priority = priorityConfig[job.priority];
  
  return (
    <motion.tr
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      onClick={() => onSelect(job)}
      className={`cursor-pointer transition-colors ${isSelected ? 'bg-surface-alt' : ''}`}
    >
      <td>
        <div className="flex items-center gap-3">
          <div className={`w-2 h-2 rounded-full ${job.status === 'running' ? 'bg-info animate-pulse' : job.status === 'completed' ? 'bg-accent' : job.status === 'failed' ? 'bg-danger' : job.status === 'scheduled' ? 'bg-info' : 'bg-muted'}`} />
          <div>
            <p className="font-medium text-fg">{job.name}</p>
            <p className="text-xs text-muted font-mono">{job.id}</p>
          </div>
        </div>
      </td>
      <td>
        <span className={`badge ${status.class}`}>{status.label}</span>
      </td>
      <td>
        <span className={`text-sm font-medium ${priority.class}`}>{priority.label}</span>
      </td>
      <td>
        <div className="flex items-center gap-2">
          <span className="text-sm text-fg">{job.region}</span>
          <span className="text-xs text-muted">({job.carbonIntensity} gCO2)</span>
        </div>
      </td>
      <td>
        {job.status === 'running' ? (
          <div className="flex items-center gap-2">
            <div className="w-24 h-1.5 bg-surface-alt rounded-full overflow-hidden">
              <motion.div
                className="h-full bg-info rounded-full"
                initial={{ width: 0 }}
                animate={{ width: `${job.progress}%` }}
                transition={{ duration: 0.5 }}
              />
            </div>
            <span className="text-xs text-muted-fg">{job.progress}%</span>
          </div>
        ) : job.duration ? (
          <span className="text-sm text-muted-fg">{formatDuration(job.duration)}</span>
        ) : (
          <span className="text-sm text-muted">--</span>
        )}
      </td>
      <td>
        <span className="text-sm text-accent">{formatCO2(job.co2Saved)}</span>
      </td>
      <td>
        <button className="btn btn-ghost btn-icon btn-sm">
          <MoreVertical className="w-4 h-4" />
        </button>
      </td>
    </motion.tr>
  );
}

interface JobDetailsPanelProps {
  job: Job;
  onClose: () => void;
  onDeleted: () => void;
}

function JobDetailsPanel({ job, onClose, onDeleted }: JobDetailsPanelProps) {
  const status = statusConfig[job.status];
  
  return (
    <motion.div
      initial={{ opacity: 0, x: 20 }}
      animate={{ opacity: 1, x: 0 }}
      exit={{ opacity: 0, x: 20 }}
      className="w-96 border-l border-border bg-surface p-6 overflow-y-auto"
    >
      <div className="flex items-center justify-between mb-6">
        <h3 className="font-semibold text-fg">Job Details</h3>
        <button onClick={onClose} className="btn btn-ghost btn-icon btn-sm">
          <X className="w-4 h-4" />
        </button>
      </div>
      
      <div className="space-y-6">
        {/* Job Info */}
        <div>
          <p className="text-lg font-medium text-fg">{job.name}</p>
          <p className="text-sm text-muted font-mono mt-1">{job.id}</p>
          <span className={`badge ${status.class} mt-2`}>{status.label}</span>
        </div>
        
        {/* Progress */}
        {job.status === 'running' && (
          <div>
            <div className="flex items-center justify-between mb-2">
              <span className="text-sm text-muted">Progress</span>
              <span className="text-sm font-medium text-fg">{job.progress}%</span>
            </div>
            <div className="w-full h-2 bg-surface-alt rounded-full overflow-hidden">
              <motion.div
                className="h-full bg-info rounded-full"
                animate={{ width: `${job.progress}%` }}
              />
            </div>
          </div>
        )}
        
        {/* Resource Usage */}
        {job.status === 'running' && (
          <div className="grid grid-cols-2 gap-4">
            <div className="p-3 rounded-lg bg-surface-alt border border-border">
              <div className="flex items-center gap-2 mb-2">
                <Cpu className="w-4 h-4 text-muted" />
                <span className="text-xs text-muted">CPU</span>
              </div>
              <p className="text-lg font-semibold text-fg">{job.cpuUsage}%</p>
            </div>
            <div className="p-3 rounded-lg bg-surface-alt border border-border">
              <div className="flex items-center gap-2 mb-2">
                <HardDrive className="w-4 h-4 text-muted" />
                <span className="text-xs text-muted">Memory</span>
              </div>
              <p className="text-lg font-semibold text-fg">{job.memoryUsage}%</p>
            </div>
          </div>
        )}
        
        {/* Details List */}
        <div className="space-y-3">
          <div className="flex items-center justify-between py-2 border-b border-border-subtle">
            <span className="text-sm text-muted">Region</span>
            <span className="text-sm text-fg">{job.region}</span>
          </div>
          <div className="flex items-center justify-between py-2 border-b border-border-subtle">
            <span className="text-sm text-muted">Carbon Intensity</span>
            <span className="text-sm text-fg">{job.carbonIntensity} gCO2/kWh</span>
          </div>
          <div className="flex items-center justify-between py-2 border-b border-border-subtle">
            <span className="text-sm text-muted">CO2 Saved</span>
            <span className="text-sm text-accent">{formatCO2(job.co2Saved)}</span>
          </div>
          <div className="flex items-center justify-between py-2 border-b border-border-subtle">
            <span className="text-sm text-muted">Container</span>
            <span className="text-sm text-fg font-mono text-xs">{job.containerImage}</span>
          </div>
          <div className="flex items-center justify-between py-2 border-b border-border-subtle">
            <span className="text-sm text-muted">Started</span>
            <span className="text-sm text-fg">{new Date(job.startedAt).toLocaleString()}</span>
          </div>
          {job.completedAt && (
            <div className="flex items-center justify-between py-2 border-b border-border-subtle">
              <span className="text-sm text-muted">Completed</span>
              <span className="text-sm text-fg">{new Date(job.completedAt).toLocaleString()}</span>
            </div>
          )}
        </div>
        
        {/* Actions */}
        {job.status === 'running' && (
          <div className="flex gap-2">
            <button className="btn btn-secondary flex-1">
              <Pause className="w-4 h-4" />
              Pause
            </button>
            <button className="btn btn-danger flex-1">
              <Square className="w-4 h-4" />
              Stop
            </button>
          </div>
        )}
        
        {job.status === 'pending' && (
          <button className="btn btn-primary w-full">
            <Play className="w-4 h-4" />
            Start Now
          </button>
        )}
        
        {(job.status === 'failed' || job.status === 'cancelled') && (
          <button className="btn btn-secondary w-full">
            <RefreshCw className="w-4 h-4" />
            Retry Job
          </button>
        )}
        <button
          className="btn btn-danger w-full"
          onClick={async () => {
            try {
              await deleteJob(job.id);
              onDeleted();
              onClose();
            } catch (e) {
              alert((e as Error).message);
            }
          }}
        >
          <Square className="w-4 h-4" />
          Delete Job
        </button>
      </div>
    </motion.div>
  );
}

type WorkloadPreset = 'light' | 'stress' | 'custom';

const defaultNewJobForm = () => ({
  name: `web-job-${Date.now()}`,
  type: 'batch' as 'batch' | 'realtime',
  cpu: 1,
  ram_mb: 512,
  disk_mb: 512,
  duration_minutes: 10,
  preferred_regions: 'NO, FR',
  scheduling_strategy: '' as '' | 'greenest' | 'balanced' | 'cheapest' | 'fastest',
  max_carbon_intensity: '',
  workload_preset: 'light' as WorkloadPreset,
  container_image: 'polinux/stress',
  container_command_json: '["stress", "--cpu", "1", "--timeout", "600s"]',
});

export default function Jobs() {
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<JobStatus | 'all'>('all');
  const [selectedJob, setSelectedJob] = useState<Job | null>(null);
  const [showFilters, setShowFilters] = useState(false);
  const [showNewJobModal, setShowNewJobModal] = useState(false);
  const [newJobForm, setNewJobForm] = useState(defaultNewJobForm);
  const [createJobError, setCreateJobError] = useState<string | null>(null);
  const [createJobLoading, setCreateJobLoading] = useState(false);
  
  const { jobs, loading, error, refresh } = useJobsData();
  const { regions } = useDashboardData();
  const filteredJobs = jobs.filter(job => {
    const matchesSearch = job.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         job.id.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesStatus = statusFilter === 'all' || job.status === statusFilter;
    return matchesSearch && matchesStatus;
  });

  const openNewJobModal = () => {
    setNewJobForm(defaultNewJobForm());
    setCreateJobError(null);
    setShowNewJobModal(true);
  };

  const onCreateJobSubmit = async (ev: FormEvent) => {
    ev.preventDefault();
    setCreateJobError(null);
    setCreateJobLoading(true);
    try {
      const pr = newJobForm.preferred_regions
        .split(',')
        .map((s) => s.trim().toUpperCase())
        .filter(Boolean);
      const maxRaw = newJobForm.max_carbon_intensity.trim();
      const maxCarbon = maxRaw === '' ? undefined : Number(maxRaw);
      if (maxRaw !== '' && (Number.isNaN(maxCarbon) || maxCarbon! < 0)) {
        setCreateJobError('max_carbon_intensity: введите число или оставьте пусто');
        setCreateJobLoading(false);
        return;
      }

      const body: Record<string, unknown> = {
        name: newJobForm.name.trim(),
        type: newJobForm.type,
        resources: {
          cpu: newJobForm.cpu,
          ram_mb: newJobForm.ram_mb,
          disk_mb: newJobForm.disk_mb,
        },
        duration_minutes: newJobForm.duration_minutes,
      };
      if (newJobForm.scheduling_strategy) {
        body.scheduling_strategy = newJobForm.scheduling_strategy;
      }
      if (pr.length > 0 || (maxCarbon !== undefined && !Number.isNaN(maxCarbon))) {
        const constraints: Record<string, unknown> = {};
        if (pr.length) constraints.preferred_regions = pr;
        if (maxCarbon !== undefined && !Number.isNaN(maxCarbon)) {
          constraints.max_carbon_intensity = maxCarbon;
        }
        body.constraints = constraints;
      }

      if (newJobForm.workload_preset === 'stress') {
        const nCpu = Math.min(Math.max(newJobForm.cpu, 1), 4);
        const sec = Math.max(30, newJobForm.duration_minutes * 60);
        body.container_image = 'polinux/stress';
        body.container_command = ['stress', '--cpu', String(nCpu), '--timeout', `${sec}s`];
      } else if (newJobForm.workload_preset === 'custom') {
        const img = newJobForm.container_image.trim();
        if (!img) {
          setCreateJobError('container_image: укажите образ');
          setCreateJobLoading(false);
          return;
        }
        let cmd: unknown;
        try {
          cmd = JSON.parse(newJobForm.container_command_json.trim() || '[]');
        } catch {
          setCreateJobError('container_command: невалидный JSON-массив');
          setCreateJobLoading(false);
          return;
        }
        if (!Array.isArray(cmd) || !cmd.every((x) => typeof x === 'string')) {
          setCreateJobError('container_command: нужен JSON-массив строк (argv)');
          setCreateJobLoading(false);
          return;
        }
        body.container_image = img;
        body.container_command = cmd as string[];
      }

      await createJob(body);
      await refresh();
      setShowNewJobModal(false);
    } catch (e) {
      setCreateJobError((e as Error).message);
    } finally {
      setCreateJobLoading(false);
    }
  };
  
  return (
    <div className="flex h-full">
      <div className="flex-1 space-y-6 overflow-y-auto">
        {/* Header */}
        <motion.div
          initial={{ opacity: 0, y: -10 }}
          animate={{ opacity: 1, y: 0 }}
          className="flex items-center justify-between"
        >
          <div>
            <h1 className="text-2xl font-semibold text-fg tracking-tight">Jobs</h1>
            <p className="text-sm text-muted mt-1">Manage and monitor your workloads</p>
          </div>
          <button type="button" className="btn btn-primary" onClick={openNewJobModal}>
            <Plus className="w-4 h-4" />
            New Job
          </button>
        </motion.div>

        <AnimatePresence>
          {showNewJobModal && (
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4"
              role="dialog"
              aria-modal="true"
              aria-labelledby="new-job-title"
              onClick={() => setShowNewJobModal(false)}
            >
              <motion.div
                initial={{ scale: 0.96, opacity: 0 }}
                animate={{ scale: 1, opacity: 1 }}
                exit={{ scale: 0.96, opacity: 0 }}
                className="card max-h-[90vh] w-full max-w-lg overflow-y-auto p-6 shadow-card"
                onClick={(e) => e.stopPropagation()}
              >
                <div className="mb-4 flex items-center justify-between">
                  <h2 id="new-job-title" className="text-lg font-semibold text-fg">
                    New job
                  </h2>
                  <button
                    type="button"
                    className="btn btn-ghost btn-icon btn-sm"
                    onClick={() => setShowNewJobModal(false)}
                    aria-label="Close"
                  >
                    <X className="w-4 h-4" />
                  </button>
                </div>
                <p className="mb-4 text-sm text-muted">
                  Тело запроса как в <code className="rounded border border-border bg-surface-alt px-1">POST /api/v1/jobs</code>
                </p>
                <form className="space-y-4" onSubmit={onCreateJobSubmit}>
                  <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                    name
                    <input
                      required
                      className="input"
                      value={newJobForm.name}
                      onChange={(e) => setNewJobForm((f) => ({ ...f, name: e.target.value }))}
                    />
                  </label>
                  <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                    type
                    <select
                      className="input"
                      value={newJobForm.type}
                      onChange={(e) =>
                        setNewJobForm((f) => ({
                          ...f,
                          type: e.target.value as 'batch' | 'realtime',
                        }))
                      }
                    >
                      <option value="batch">batch</option>
                      <option value="realtime">realtime</option>
                    </select>
                  </label>
                  <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                    <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                      cpu
                      <input
                        type="number"
                        min={1}
                        required
                        className="input"
                        value={newJobForm.cpu}
                        onChange={(e) => setNewJobForm((f) => ({ ...f, cpu: Number(e.target.value) }))}
                      />
                    </label>
                    <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                      ram_mb
                      <input
                        type="number"
                        min={1}
                        required
                        className="input"
                        value={newJobForm.ram_mb}
                        onChange={(e) => setNewJobForm((f) => ({ ...f, ram_mb: Number(e.target.value) }))}
                      />
                    </label>
                    <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                      disk_mb
                      <input
                        type="number"
                        min={0}
                        required
                        className="input"
                        value={newJobForm.disk_mb}
                        onChange={(e) => setNewJobForm((f) => ({ ...f, disk_mb: Number(e.target.value) }))}
                      />
                    </label>
                  </div>
                  <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                    duration_minutes
                    <input
                      type="number"
                      min={1}
                      required
                      className="input"
                      value={newJobForm.duration_minutes}
                      onChange={(e) => setNewJobForm((f) => ({ ...f, duration_minutes: Number(e.target.value) }))}
                    />
                  </label>
                  <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                    constraints.preferred_regions (через запятую, например NO, FR)
                    <input
                      className="input font-mono text-xs"
                      placeholder="NO, FR"
                      value={newJobForm.preferred_regions}
                      onChange={(e) => setNewJobForm((f) => ({ ...f, preferred_regions: e.target.value }))}
                    />
                  </label>
                  <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                    constraints.max_carbon_intensity (опционально)
                    <input
                      className="input font-mono text-xs"
                      placeholder="например 200"
                      value={newJobForm.max_carbon_intensity}
                      onChange={(e) => setNewJobForm((f) => ({ ...f, max_carbon_intensity: e.target.value }))}
                    />
                  </label>
                  <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                    scheduling_strategy (по умолчанию greenest, если пусто)
                    <select
                      className="input"
                      value={newJobForm.scheduling_strategy}
                      onChange={(e) =>
                        setNewJobForm((f) => ({
                          ...f,
                          scheduling_strategy: e.target.value as typeof f.scheduling_strategy,
                        }))
                      }
                    >
                      <option value="">default (greenest)</option>
                      <option value="greenest">greenest</option>
                      <option value="balanced">balanced</option>
                      <option value="cheapest">cheapest</option>
                      <option value="fastest">fastest</option>
                    </select>
                  </label>
                  <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                    Нагрузка (workload)
                    <select
                      className="input"
                      value={newJobForm.workload_preset}
                      onChange={(e) =>
                        setNewJobForm((f) => ({
                          ...f,
                          workload_preset: e.target.value as WorkloadPreset,
                        }))
                      }
                    >
                      <option value="light">Лёгкая (busybox sleep — по умолчанию API)</option>
                      <option value="stress">CPU stress (polinux/stress)</option>
                      <option value="custom">Свой образ и argv (JSON)</option>
                    </select>
                  </label>
                  {newJobForm.workload_preset === 'stress' && (
                    <p className="text-xs text-muted leading-relaxed">
                      Используется <span className="font-mono">stress --cpu</span> до{' '}
                      {Math.min(Math.max(newJobForm.cpu, 1), 4)} потоков и таймаут{' '}
                      {Math.max(30, newJobForm.duration_minutes * 60)}s. При необходимости прогрейте образ на нодах
                      заранее.
                    </p>
                  )}
                  {newJobForm.workload_preset === 'custom' && (
                    <>
                      <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                        container_image
                        <input
                          className="input font-mono text-xs"
                          value={newJobForm.container_image}
                          onChange={(e) =>
                            setNewJobForm((f) => ({ ...f, container_image: e.target.value }))
                          }
                        />
                      </label>
                      <label className="flex flex-col gap-1.5 text-sm text-muted-fg">
                        container_command (JSON-массив строк)
                        <textarea
                          className="input min-h-[88px] font-mono text-xs"
                          value={newJobForm.container_command_json}
                          onChange={(e) =>
                            setNewJobForm((f) => ({ ...f, container_command_json: e.target.value }))
                          }
                          spellCheck={false}
                        />
                      </label>
                    </>
                  )}
                  {createJobError && <p className="text-sm text-danger">{createJobError}</p>}
                  <div className="flex flex-wrap justify-end gap-2 pt-2">
                    <button
                      type="button"
                      className="btn btn-secondary"
                      onClick={() => setShowNewJobModal(false)}
                    >
                      Cancel
                    </button>
                    <button type="submit" className="btn btn-primary" disabled={createJobLoading}>
                      {createJobLoading ? 'Creating…' : 'Create job'}
                    </button>
                  </div>
                </form>
              </motion.div>
            </motion.div>
          )}
        </AnimatePresence>
        {error && <p className="text-sm text-danger">{error}</p>}
        {loading && <p className="text-sm text-muted">Loading jobs...</p>}
        
        {/* Search and Filters */}
        <div className="flex items-center gap-3">
          <div className="relative flex-1 max-w-md">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted" />
            <input
              type="text"
              placeholder="Search jobs..."
              value={searchQuery}
              onChange={e => setSearchQuery(e.target.value)}
              className="input pl-10"
            />
          </div>
          
          <div className="relative">
            <button
              onClick={() => setShowFilters(!showFilters)}
              className="btn btn-secondary"
            >
              <Filter className="w-4 h-4" />
              Filter
              <ChevronDown className={`w-4 h-4 transition-transform ${showFilters ? 'rotate-180' : ''}`} />
            </button>
            
            <AnimatePresence>
              {showFilters && (
                <motion.div
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: 10 }}
                  className="absolute top-full right-0 mt-2 w-48 bg-surface border border-border rounded-lg shadow-card p-2 z-10"
                >
                  <p className="text-xs text-muted px-2 py-1 mb-1">Status</p>
                  {(['all', 'pending', 'scheduled', 'running', 'completed', 'failed', 'cancelled'] as const).map(status => (
                    <button
                      key={status}
                      onClick={() => {
                        setStatusFilter(status);
                        setShowFilters(false);
                      }}
                      className={`w-full text-left px-3 py-2 rounded-md text-sm transition-colors ${
                        statusFilter === status ? 'bg-surface-alt text-fg' : 'text-muted-fg hover:bg-surface-alt hover:text-fg'
                      }`}
                    >
                      {status === 'all' ? 'All' : statusConfig[status].label}
                    </button>
                  ))}
                </motion.div>
              )}
            </AnimatePresence>
          </div>
        </div>
        
        {/* Stats Row */}
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-5">
          {[
            { label: 'Scheduled', count: jobs.filter(j => j.status === 'scheduled').length, color: 'info' },
            { label: 'Running', count: jobs.filter(j => j.status === 'running').length, color: 'info' },
            { label: 'Pending', count: jobs.filter(j => j.status === 'pending').length, color: 'muted' },
            { label: 'Completed', count: jobs.filter(j => j.status === 'completed').length, color: 'accent' },
            { label: 'Failed', count: jobs.filter(j => j.status === 'failed').length, color: 'danger' },
          ].map(stat => (
            <div key={stat.label} className="card py-3">
              <div className="flex items-center gap-3">
                <div className={`w-2 h-2 rounded-full bg-${stat.color}`} />
                <span className="text-sm text-muted">{stat.label}</span>
                <span className="ml-auto text-lg font-semibold text-fg">{stat.count}</span>
              </div>
            </div>
          ))}
        </div>
        
        {/* Jobs Table */}
        <div className="table-container">
          <table className="table">
            <thead>
              <tr>
                <th>Job</th>
                <th>Status</th>
                <th>Priority</th>
                <th>Region</th>
                <th>Progress / Duration</th>
                <th>CO2 Saved</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              <AnimatePresence>
                {filteredJobs.map((job) => (
                  <JobRow
                    key={job.id}
                    job={job}
                    onSelect={(pickedJob) => {
                      const mappedRegion = regions.find((r) => r.id === pickedJob.region || r.countryCode.toLowerCase() === pickedJob.region);
                      setSelectedJob({
                        ...pickedJob,
                        region: mappedRegion?.id || pickedJob.region,
                      });
                    }}
                    isSelected={selectedJob?.id === job.id}
                  />
                ))}
              </AnimatePresence>
            </tbody>
          </table>
        </div>
        
        {filteredJobs.length === 0 && (
          <div className="empty-state">
            <Search className="empty-state-icon" />
            <h3 className="empty-state-title">No jobs found</h3>
            <p className="empty-state-description">
              Try adjusting your search or filter criteria
            </p>
          </div>
        )}
      </div>
      
      {/* Details Panel */}
      <AnimatePresence>
        {selectedJob && (
          <JobDetailsPanel
            job={selectedJob}
            onClose={() => setSelectedJob(null)}
            onDeleted={() => void refresh()}
          />
        )}
      </AnimatePresence>
    </div>
  );
}
