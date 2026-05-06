import { useState } from 'react';
import { motion } from 'framer-motion';
import { Leaf, Activity, CheckCircle2, AlertTriangle, TrendingDown, Clock } from 'lucide-react';
import WorldMap from './WorldMap';
import StatCard from './StatCard';
import RegionSelector from './RegionSelector';
import { formatCO2 } from '../mockData';
import { useDashboardData } from '../dataLayer';

export default function Dashboard() {
  const [selectedRegion, setSelectedRegion] = useState<string | null>(null);
  const { metrics, regions, connections, loading, error } = useDashboardData();
  
  return (
    <div className="space-y-6">
      {/* Header */}
      <motion.div
        initial={{ opacity: 0, y: -10 }}
        animate={{ opacity: 1, y: 0 }}
        className="flex items-center justify-between"
      >
        <div>
          <h1 className="text-2xl font-semibold text-fg tracking-tight">Dashboard</h1>
          <p className="text-sm text-muted mt-1">Carbon-aware workload orchestration overview</p>
        </div>
        <div className="flex items-center gap-2">
          <span className="text-xs text-muted">Last updated:</span>
          <span className="text-xs text-muted-fg">{loading ? 'Loading...' : new Date().toLocaleTimeString()}</span>
        </div>
      </motion.div>
      {error && <p className="text-sm text-danger">{error}</p>}
      
      {/* Stats Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title="CO2 Saved"
          value={formatCO2(metrics.totalCO2Saved)}
          subtitle="This month"
          icon={Leaf}
          trend={{ value: 23, label: 'vs last month' }}
          color="accent"
          delay={0}
        />
        <StatCard
          title="Active Jobs"
          value={metrics.activeJobs}
          subtitle={`of ${metrics.totalJobs} total`}
          icon={Activity}
          color="info"
          delay={0.1}
        />
        <StatCard
          title="Completed"
          value={metrics.completedJobs}
          subtitle={`${((metrics.completedJobs / metrics.totalJobs) * 100).toFixed(1)}% success rate`}
          icon={CheckCircle2}
          color="accent"
          delay={0.2}
        />
        <StatCard
          title="Avg Carbon Intensity"
          value={`${metrics.avgCarbonIntensity}`}
          subtitle="gCO2/kWh"
          icon={TrendingDown}
          trend={{ value: 12, label: 'improvement' }}
          color="accent"
          delay={0.3}
        />
      </div>
      
      {/* Main Content Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* World Map - spans 2 columns */}
        <div className="lg:col-span-2">
          <WorldMap
            regions={regions}
            connections={connections}
            selectedRegion={selectedRegion}
            onRegionSelect={setSelectedRegion}
          />
        </div>
        
        {/* Region Selector */}
        <div className="lg:col-span-1">
          <RegionSelector
            regions={regions}
            onRegionSelect={setSelectedRegion}
          />
        </div>
      </div>
      
      {/* Quick Stats Row */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.4 }}
          className="card"
        >
          <div className="flex items-center gap-3">
            <div className="stat-icon bg-warning/10 border border-warning/20">
              <AlertTriangle className="w-5 h-5 text-warning" />
            </div>
            <div>
              <p className="text-sm text-muted">Failed Jobs</p>
              <p className="text-xl font-semibold text-fg">{metrics.failedJobs}</p>
            </div>
          </div>
        </motion.div>
        
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.5 }}
          className="card"
        >
          <div className="flex items-center gap-3">
            <div className="stat-icon bg-info/10 border border-info/20">
              <Clock className="w-5 h-5 text-info" />
            </div>
            <div>
              <p className="text-sm text-muted">Avg Latency</p>
              <p className="text-xl font-semibold text-fg">{metrics.avgLatency}ms</p>
            </div>
          </div>
        </motion.div>
        
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.6 }}
          className="card"
        >
          <div className="flex items-center gap-3">
            <div className="stat-icon bg-accent/10 border border-accent/20">
              <Activity className="w-5 h-5 text-accent" />
            </div>
            <div>
              <p className="text-sm text-muted">System Uptime</p>
              <p className="text-xl font-semibold text-fg">{metrics.uptime}%</p>
            </div>
          </div>
        </motion.div>
      </div>
    </div>
  );
}
