import { useState } from 'react';
import { motion } from 'framer-motion';
import { 
  Globe, 
  Zap, 
  Clock, 
  Server, 
  Activity,
  Leaf
} from 'lucide-react';
import WorldMap from './WorldMap';
import type { Region } from '../types';
import { mockConnections } from '../mockData';
import { useDashboardData } from '../dataLayer';

function getCarbonBadge(intensity: number): { label: string; class: string } {
  if (intensity < 50) return { label: 'Excellent', class: 'badge-success' };
  if (intensity < 100) return { label: 'Good', class: 'badge-success' };
  if (intensity < 200) return { label: 'Moderate', class: 'badge-warning' };
  if (intensity < 350) return { label: 'High', class: 'badge-warning' };
  return { label: 'Very High', class: 'badge-danger' };
}

function RegionCard({ region, isSelected, onSelect }: { 
  region: Region; 
  isSelected: boolean;
  onSelect: () => void;
}) {
  const carbonBadge = getCarbonBadge(region.carbonIntensity);
  const capacityPercent = Math.round((region.activeJobs / region.capacity) * 100);
  
  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      whileHover={{ y: -2 }}
      onClick={onSelect}
      className={`card cursor-pointer transition-all ${
        isSelected ? 'border-accent/50 ring-1 ring-accent/20' : ''
      }`}
    >
      <div className="flex items-start justify-between mb-4">
        <div className="flex items-center gap-3">
          <div className={`w-10 h-10 rounded-lg flex items-center justify-center text-lg font-bold ${
            region.status === 'online' ? 'bg-accent/10 text-accent' :
            region.status === 'degraded' ? 'bg-warning/10 text-warning' :
            'bg-muted/10 text-muted'
          }`}>
            {region.countryCode}
          </div>
          <div>
            <h3 className="font-medium text-fg">{region.name}</h3>
            <p className="text-xs text-muted">{region.country}</p>
          </div>
        </div>
        <div className={`status-dot ${region.status}`} />
      </div>
      
      <div className="grid grid-cols-2 gap-3 mb-4">
        <div className="flex items-center gap-2">
          <Zap className="w-4 h-4 text-muted" />
          <div>
            <p className="text-xs text-muted">Carbon</p>
            <p className="text-sm font-medium text-fg">{region.carbonIntensity} <span className="text-muted text-xs">gCO2</span></p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Clock className="w-4 h-4 text-muted" />
          <div>
            <p className="text-xs text-muted">Latency</p>
            <p className="text-sm font-medium text-fg">{region.latency} <span className="text-muted text-xs">ms</span></p>
          </div>
        </div>
      </div>
      
      <div className="mb-3">
        <div className="flex items-center justify-between mb-1.5">
          <span className="text-xs text-muted">Capacity</span>
          <span className="text-xs text-muted-fg">{region.activeJobs}/{region.capacity}</span>
        </div>
        <div className="w-full h-1.5 bg-surface-alt rounded-full overflow-hidden">
          <motion.div
            className={`h-full rounded-full ${
              capacityPercent > 80 ? 'bg-danger' : capacityPercent > 60 ? 'bg-warning' : 'bg-accent'
            }`}
            initial={{ width: 0 }}
            animate={{ width: `${capacityPercent}%` }}
            transition={{ duration: 0.5 }}
          />
        </div>
      </div>
      
      <div className="flex items-center justify-between pt-3 border-t border-border-subtle">
        <span className={`badge ${carbonBadge.class}`}>{carbonBadge.label}</span>
        <span className="text-xs text-muted">{region.energySource.split('(')[0]}</span>
      </div>
    </motion.div>
  );
}

export default function Regions() {
  const [selectedRegion, setSelectedRegion] = useState<string | null>(null);
  const [sortBy, setSortBy] = useState<'carbon' | 'latency' | 'capacity'>('carbon');
  const { regions, loading, error } = useDashboardData();
  
  const sortedRegions = [...regions].sort((a, b) => {
    switch (sortBy) {
      case 'carbon': return a.carbonIntensity - b.carbonIntensity;
      case 'latency': return a.latency - b.latency;
      case 'capacity': return (b.activeJobs / b.capacity) - (a.activeJobs / a.capacity);
      default: return 0;
    }
  });
  
  // Calculate totals
  const totalActiveJobs = regions.reduce((sum, r) => sum + r.activeJobs, 0);
  const avgCarbonIntensity = Math.round(
    regions.reduce((sum, r) => sum + r.carbonIntensity, 0) / Math.max(regions.length, 1)
  );
  const onlineRegions = regions.filter(r => r.status === 'online').length;
  
  return (
    <div className="space-y-6">
      {/* Header */}
      <motion.div
        initial={{ opacity: 0, y: -10 }}
        animate={{ opacity: 1, y: 0 }}
        className="flex items-center justify-between"
      >
        <div>
          <h1 className="text-2xl font-semibold text-fg tracking-tight">Regions</h1>
          <p className="text-sm text-muted mt-1">Global infrastructure and carbon intensity</p>
        </div>
      </motion.div>
      
      {/* Stats */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <div className="card py-4">
          <div className="flex items-center gap-3">
            <div className="stat-icon bg-accent/10 border border-accent/20">
              <Globe className="w-5 h-5 text-accent" />
            </div>
            <div>
              <p className="text-xs text-muted">Online Regions</p>
              <p className="text-xl font-semibold text-fg">{onlineRegions}/{regions.length}</p>
            </div>
          </div>
        </div>
        <div className="card py-4">
          <div className="flex items-center gap-3">
            <div className="stat-icon bg-info/10 border border-info/20">
              <Activity className="w-5 h-5 text-info" />
            </div>
            <div>
              <p className="text-xs text-muted">Active Jobs</p>
              <p className="text-xl font-semibold text-fg">{totalActiveJobs}</p>
            </div>
          </div>
        </div>
        <div className="card py-4">
          <div className="flex items-center gap-3">
            <div className="stat-icon bg-warning/10 border border-warning/20">
              <Zap className="w-5 h-5 text-warning" />
            </div>
            <div>
              <p className="text-xs text-muted">Avg Carbon</p>
              <p className="text-xl font-semibold text-fg">{avgCarbonIntensity} <span className="text-sm text-muted">gCO2</span></p>
            </div>
          </div>
        </div>
        <div className="card py-4">
          <div className="flex items-center gap-3">
            <div className="stat-icon bg-accent/10 border border-accent/20">
              <Leaf className="w-5 h-5 text-accent" />
            </div>
            <div>
              <p className="text-xs text-muted">Greenest Region</p>
              <p className="text-xl font-semibold text-fg">{sortedRegions[0]?.countryCode}</p>
            </div>
          </div>
        </div>
      </div>
      
      {/* World Map */}
      {error && <p className="text-sm text-danger">{error}</p>}
      {loading && <p className="text-sm text-muted">Loading regions...</p>}
      <WorldMap
        regions={regions}
        connections={mockConnections}
        selectedRegion={selectedRegion}
        onRegionSelect={setSelectedRegion}
      />
      
      {/* Sort Controls */}
      <div className="flex items-center gap-2">
        <span className="text-sm text-muted">Sort by:</span>
        <div className="tabs">
          {(['carbon', 'latency', 'capacity'] as const).map(option => (
            <button
              key={option}
              onClick={() => setSortBy(option)}
              className={`tab ${sortBy === option ? 'active' : ''}`}
            >
              {option === 'carbon' && <Leaf className="w-3.5 h-3.5" />}
              {option === 'latency' && <Clock className="w-3.5 h-3.5" />}
              {option === 'capacity' && <Server className="w-3.5 h-3.5" />}
              {option.charAt(0).toUpperCase() + option.slice(1)}
            </button>
          ))}
        </div>
      </div>
      
      {/* Regions Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {sortedRegions.map((region, i) => (
          <motion.div
            key={region.id}
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: i * 0.05 }}
          >
            <RegionCard
              region={region}
              isSelected={selectedRegion === region.id}
              onSelect={() => setSelectedRegion(
                selectedRegion === region.id ? null : region.id
              )}
            />
          </motion.div>
        ))}
      </div>
    </div>
  );
}
