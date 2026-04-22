import { useState, useMemo } from 'react';
import { motion } from 'framer-motion';
import { Sparkles, Leaf, Clock, DollarSign, ChevronRight } from 'lucide-react';
import type { Region, SelectorWeights, RegionRecommendation } from '../types';

interface RegionSelectorProps {
  regions: Region[];
  onRegionSelect: (regionId: string) => void;
}

function calculateScore(
  region: Region,
  weights: SelectorWeights
): RegionRecommendation {
  const totalWeight = weights.carbon + weights.latency + weights.cost;
  if (totalWeight === 0) {
    return {
      region,
      score: 0,
      carbonScore: 0,
      latencyScore: 0,
      costScore: 0,
      reasoning: 'No weights configured',
    };
  }
  
  // Normalize scores (lower is better for carbon, latency, cost)
  const maxCarbon = 500;
  const maxLatency = 150;
  const maxCost = 100;
  
  const carbonScore = Math.max(0, 100 - (region.carbonIntensity / maxCarbon) * 100);
  const latencyScore = Math.max(0, 100 - (region.latency / maxLatency) * 100);
  const costScore = Math.max(0, 100 - (region.cost / maxCost) * 100);
  
  const score = (
    (carbonScore * weights.carbon) +
    (latencyScore * weights.latency) +
    (costScore * weights.cost)
  ) / totalWeight;
  
  // Generate reasoning
  const reasons: string[] = [];
  if (weights.carbon > 50 && carbonScore > 70) {
    reasons.push(`Low carbon (${region.carbonIntensity} gCO2/kWh)`);
  }
  if (weights.latency > 50 && latencyScore > 70) {
    reasons.push(`Fast response (${region.latency}ms)`);
  }
  if (weights.cost > 50 && costScore > 70) {
    reasons.push('Cost efficient');
  }
  
  return {
    region,
    score,
    carbonScore,
    latencyScore,
    costScore,
    reasoning: reasons.length > 0 ? reasons.join(' • ') : 'Balanced choice',
  };
}

export default function RegionSelector({ regions, onRegionSelect }: RegionSelectorProps) {
  const [weights, setWeights] = useState<SelectorWeights>({
    carbon: 70,
    latency: 20,
    cost: 10,
  });
  
  const recommendations = useMemo(() => {
    return regions
      .filter(r => r.status === 'online')
      .map(region => calculateScore(region, weights))
      .sort((a, b) => b.score - a.score);
  }, [regions, weights]);
  
  const topRecommendation = recommendations[0];
  
  return (
    <div className="card">
      <div className="card-header">
        <h3 className="card-title flex items-center gap-2">
          <Sparkles className="w-4 h-4 text-accent" />
          Smart Region Selector
        </h3>
      </div>
      
      {/* Weight Sliders */}
      <div className="space-y-4 mb-6">
        <div>
          <div className="flex items-center justify-between mb-2">
            <label className="flex items-center gap-2 text-sm text-muted-fg">
              <Leaf className="w-4 h-4 text-accent" />
              Carbon Priority
            </label>
            <span className="text-sm font-medium text-fg">{weights.carbon}%</span>
          </div>
          <input
            type="range"
            min="0"
            max="100"
            value={weights.carbon}
            onChange={e => setWeights({ ...weights, carbon: Number(e.target.value) })}
            className="slider"
          />
        </div>
        
        <div>
          <div className="flex items-center justify-between mb-2">
            <label className="flex items-center gap-2 text-sm text-muted-fg">
              <Clock className="w-4 h-4 text-info" />
              Latency Priority
            </label>
            <span className="text-sm font-medium text-fg">{weights.latency}%</span>
          </div>
          <input
            type="range"
            min="0"
            max="100"
            value={weights.latency}
            onChange={e => setWeights({ ...weights, latency: Number(e.target.value) })}
            className="slider"
          />
        </div>
        
        <div>
          <div className="flex items-center justify-between mb-2">
            <label className="flex items-center gap-2 text-sm text-muted-fg">
              <DollarSign className="w-4 h-4 text-warning" />
              Cost Priority
            </label>
            <span className="text-sm font-medium text-fg">{weights.cost}%</span>
          </div>
          <input
            type="range"
            min="0"
            max="100"
            value={weights.cost}
            onChange={e => setWeights({ ...weights, cost: Number(e.target.value) })}
            className="slider"
          />
        </div>
      </div>
      
      {/* Top Recommendation */}
      {topRecommendation && (
        <motion.div
          layout
          className="bg-accent/5 border border-accent/20 rounded-lg p-4 mb-4"
        >
          <div className="flex items-center justify-between mb-2">
            <span className="text-xs font-medium text-accent uppercase tracking-wider">
              Recommended
            </span>
            <span className="text-sm font-semibold text-accent">
              {topRecommendation.score.toFixed(1)} score
            </span>
          </div>
          <div className="flex items-center justify-between">
            <div>
              <p className="font-medium text-fg">{topRecommendation.region.name}</p>
              <p className="text-xs text-muted mt-0.5">{topRecommendation.reasoning}</p>
            </div>
            <button
              onClick={() => onRegionSelect(topRecommendation.region.id)}
              className="btn btn-primary btn-sm"
            >
              Select
              <ChevronRight className="w-4 h-4" />
            </button>
          </div>
        </motion.div>
      )}
      
      {/* Alternatives List */}
      <div className="space-y-2">
        <span className="text-xs font-medium text-muted uppercase tracking-wider">
          Alternatives
        </span>
        {recommendations.slice(1, 4).map((rec, i) => (
          <motion.button
            key={rec.region.id}
            initial={{ opacity: 0, x: -10 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ delay: i * 0.1 }}
            onClick={() => onRegionSelect(rec.region.id)}
            className="w-full flex items-center justify-between p-3 rounded-lg border border-border hover:border-border/80 hover:bg-surface-alt/50 transition-all text-left"
          >
            <div className="flex items-center gap-3">
              <div className="w-8 h-8 rounded-lg bg-surface-alt flex items-center justify-center text-xs font-medium text-muted-fg">
                #{i + 2}
              </div>
              <div>
                <p className="text-sm font-medium text-fg">{rec.region.name}</p>
                <p className="text-xs text-muted">{rec.region.countryCode} • {rec.region.carbonIntensity} gCO2/kWh</p>
              </div>
            </div>
            <span className="text-sm text-muted-fg">{rec.score.toFixed(1)}</span>
          </motion.button>
        ))}
      </div>
    </div>
  );
}
