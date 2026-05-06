import { useState } from 'react';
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
          <div className={`w-2 h-2 rounded-full ${job.status === 'running' ? 'bg-info animate-pulse' : job.status === 'completed' ? 'bg-accent' : job.status === 'failed' ? 'bg-danger' : 'bg-muted'}`} />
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

export default function Jobs() {
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<JobStatus | 'all'>('all');
  const [selectedJob, setSelectedJob] = useState<Job | null>(null);
  const [showFilters, setShowFilters] = useState(false);
  
  const { jobs, loading, error, refresh } = useJobsData();
  const { regions } = useDashboardData();
  const filteredJobs = jobs.filter(job => {
    const matchesSearch = job.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         job.id.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesStatus = statusFilter === 'all' || job.status === statusFilter;
    return matchesSearch && matchesStatus;
  });
  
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
          <button
            className="btn btn-primary"
            onClick={async () => {
              try {
                await createJob({
                  name: `web-job-${Date.now()}`,
                  type: "batch",
                  resources: { cpu: 1, ram_mb: 512, disk_mb: 512 },
                  duration_minutes: 10,
                });
                await refresh();
              } catch (e) {
                alert((e as Error).message);
              }
            }}
          >
            <Plus className="w-4 h-4" />
            New Job
          </button>
        </motion.div>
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
                  {(['all', 'pending', 'running', 'completed', 'failed'] as const).map(status => (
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
        <div className="grid grid-cols-4 gap-4">
          {[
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
