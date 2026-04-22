import { useState, useMemo } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { Activity, Zap, Clock, Server } from 'lucide-react';
import type { Region, ServerConnection } from '../types';

interface WorldMapProps {
  regions: Region[];
  connections: ServerConnection[];
  selectedRegion: string | null;
  onRegionSelect: (regionId: string | null) => void;
}

// Simplified world map SVG path (continents outline)
const WORLD_PATH = `M 145 85 Q 155 75 175 78 Q 195 72 210 80 Q 225 75 245 82 Q 260 78 275 85 Q 285 80 295 88 
L 300 95 Q 305 100 300 110 Q 295 120 285 125 Q 275 130 260 128 Q 245 135 225 130 Q 205 140 185 135 
Q 165 145 150 138 L 145 130 Q 140 120 142 105 Q 143 95 145 85 Z
M 65 90 Q 80 82 100 85 Q 115 80 130 88 Q 140 85 145 95 L 145 110 Q 140 125 125 130 Q 110 138 90 135 
Q 75 140 60 135 Q 50 130 45 120 Q 40 105 50 95 Q 55 88 65 90 Z
M 320 100 Q 340 92 360 98 Q 375 95 390 102 Q 405 98 420 105 Q 435 100 450 108 L 455 120 
Q 458 135 450 145 Q 440 155 420 150 Q 400 160 375 155 Q 355 162 335 155 Q 320 160 310 150 
Q 305 140 308 125 Q 310 110 320 100 Z
M 470 85 Q 490 78 510 85 Q 530 80 545 90 L 550 105 Q 555 120 545 135 Q 530 145 505 140 
Q 485 148 465 142 Q 450 145 445 135 Q 440 120 450 105 Q 458 92 470 85 Z
M 380 170 Q 400 165 420 172 Q 440 168 455 178 L 460 195 Q 462 215 450 230 Q 435 242 410 238 
Q 385 245 365 238 Q 350 242 345 230 Q 340 215 350 195 Q 360 178 380 170 Z
M 100 170 Q 125 162 150 170 Q 175 165 195 175 Q 210 170 220 182 L 225 200 Q 228 220 215 240 
Q 195 258 165 252 Q 135 260 110 252 Q 90 258 82 242 Q 75 220 85 198 Q 92 178 100 170 Z`;

// Convert lat/lng to SVG coordinates
function latLngToXY(lat: number, lng: number, width: number, height: number): { x: number; y: number } {
  const x = ((lng + 180) / 360) * width;
  const y = ((90 - lat) / 180) * height;
  return { x, y };
}

// Get carbon intensity color
function getCarbonColor(intensity: number): string {
  if (intensity < 50) return '#22c55e'; // Green - excellent
  if (intensity < 100) return '#84cc16'; // Lime - good
  if (intensity < 200) return '#eab308'; // Yellow - moderate
  if (intensity < 350) return '#f97316'; // Orange - high
  return '#ef4444'; // Red - very high
}

// Get status color
function getStatusColor(status: string): string {
  switch (status) {
    case 'online': return '#22c55e';
    case 'degraded': return '#f59e0b';
    case 'offline': return '#ef4444';
    default: return '#71717a';
  }
}

export default function WorldMap({ regions, connections, selectedRegion, onRegionSelect }: WorldMapProps) {
  const [hoveredRegion, setHoveredRegion] = useState<string | null>(null);
  
  const svgWidth = 600;
  const svgHeight = 320;
  
  const regionPositions = useMemo(() => {
    return regions.map(region => ({
      ...region,
      ...latLngToXY(region.coordinates.lat, region.coordinates.lng, svgWidth, svgHeight),
    }));
  }, [regions]);
  
  const connectionLines = useMemo(() => {
    return connections.map(conn => {
      const from = regionPositions.find(r => r.id === conn.from);
      const to = regionPositions.find(r => r.id === conn.to);
      if (!from || !to) return null;
      return { ...conn, fromPos: { x: from.x, y: from.y }, toPos: { x: to.x, y: to.y } };
    }).filter(Boolean);
  }, [connections, regionPositions]);
  
  const activeRegion = selectedRegion || hoveredRegion;
  const activeRegionData = regions.find(r => r.id === activeRegion);
  
  return (
    <div className="card relative overflow-hidden">
      <div className="card-header">
        <h3 className="card-title">Global Infrastructure</h3>
        <div className="flex items-center gap-4 text-xs text-muted">
          <span className="flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-full bg-accent" />
            Low CO2
          </span>
          <span className="flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-full bg-warning" />
            Medium
          </span>
          <span className="flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-full bg-danger" />
            High
          </span>
        </div>
      </div>
      
      <div className="relative">
        <svg
          viewBox={`0 0 ${svgWidth} ${svgHeight}`}
          className="w-full h-auto"
          style={{ minHeight: 280 }}
        >
          <defs>
            {/* Glow filter for nodes */}
            <filter id="glow" x="-50%" y="-50%" width="200%" height="200%">
              <feGaussianBlur stdDeviation="3" result="blur" />
              <feMerge>
                <feMergeNode in="blur" />
                <feMergeNode in="SourceGraphic" />
              </feMerge>
            </filter>
            
            {/* Gradient for connections */}
            <linearGradient id="connectionGradient" x1="0%" y1="0%" x2="100%" y2="0%">
              <stop offset="0%" stopColor="#22c55e" stopOpacity="0.3" />
              <stop offset="50%" stopColor="#22c55e" stopOpacity="0.6" />
              <stop offset="100%" stopColor="#22c55e" stopOpacity="0.3" />
            </linearGradient>
            
            {/* Animated dash for active connections */}
            <pattern id="movingDash" patternUnits="userSpaceOnUse" width="12" height="1">
              <line x1="0" y1="0" x2="6" y2="0" stroke="#22c55e" strokeWidth="1.5" strokeLinecap="round">
                <animate attributeName="x1" from="0" to="12" dur="1s" repeatCount="indefinite" />
                <animate attributeName="x2" from="6" to="18" dur="1s" repeatCount="indefinite" />
              </line>
            </pattern>
          </defs>
          
          {/* World map background */}
          <path
            d={WORLD_PATH}
            fill="none"
            stroke="#27272a"
            strokeWidth="1"
            opacity="0.5"
          />
          
          {/* Grid lines */}
          {[0, 1, 2, 3].map(i => (
            <line
              key={`h-${i}`}
              x1="0"
              y1={80 + i * 50}
              x2={svgWidth}
              y2={80 + i * 50}
              stroke="#1f1f23"
              strokeWidth="0.5"
              strokeDasharray="4 4"
            />
          ))}
          {[0, 1, 2, 3, 4, 5].map(i => (
            <line
              key={`v-${i}`}
              x1={100 + i * 80}
              y1="0"
              x2={100 + i * 80}
              y2={svgHeight}
              stroke="#1f1f23"
              strokeWidth="0.5"
              strokeDasharray="4 4"
            />
          ))}
          
          {/* Connection lines */}
          {connectionLines.map((conn, i) => {
            if (!conn) return null;
            const isActive = conn.active && (conn.from === activeRegion || conn.to === activeRegion);
            return (
              <g key={i}>
                <line
                  x1={conn.fromPos.x}
                  y1={conn.fromPos.y}
                  x2={conn.toPos.x}
                  y2={conn.toPos.y}
                  stroke={isActive ? '#22c55e' : '#27272a'}
                  strokeWidth={isActive ? 1.5 : 1}
                  strokeDasharray={conn.active ? 'none' : '4 4'}
                  opacity={isActive ? 0.8 : 0.4}
                  className="transition-all duration-300"
                />
                {isActive && (
                  <circle r="2" fill="#22c55e">
                    <animateMotion
                      dur="2s"
                      repeatCount="indefinite"
                      path={`M ${conn.fromPos.x} ${conn.fromPos.y} L ${conn.toPos.x} ${conn.toPos.y}`}
                    />
                  </circle>
                )}
              </g>
            );
          })}
          
          {/* Region nodes */}
          {regionPositions.map(region => {
            const isSelected = region.id === selectedRegion;
            const isHovered = region.id === hoveredRegion;
            const isActive = isSelected || isHovered;
            const carbonColor = getCarbonColor(region.carbonIntensity);
            const statusColor = getStatusColor(region.status);
            
            return (
              <g
                key={region.id}
                className="cursor-pointer"
                onClick={() => onRegionSelect(isSelected ? null : region.id)}
                onMouseEnter={() => setHoveredRegion(region.id)}
                onMouseLeave={() => setHoveredRegion(null)}
              >
                {/* Outer glow ring */}
                <circle
                  cx={region.x}
                  cy={region.y}
                  r={isActive ? 20 : 14}
                  fill={`${carbonColor}10`}
                  stroke={carbonColor}
                  strokeWidth={isActive ? 1.5 : 0.5}
                  className="transition-all duration-300"
                  filter={isActive ? 'url(#glow)' : undefined}
                />
                
                {/* Inner circle */}
                <circle
                  cx={region.x}
                  cy={region.y}
                  r={isActive ? 8 : 6}
                  fill={carbonColor}
                  className="transition-all duration-300"
                />
                
                {/* Status indicator */}
                <circle
                  cx={region.x + (isActive ? 14 : 10)}
                  cy={region.y - (isActive ? 14 : 10)}
                  r="4"
                  fill="#111113"
                  stroke="#27272a"
                  strokeWidth="1"
                />
                <circle
                  cx={region.x + (isActive ? 14 : 10)}
                  cy={region.y - (isActive ? 14 : 10)}
                  r="2.5"
                  fill={statusColor}
                  className={region.status === 'online' ? 'animate-pulse-slow' : ''}
                />
                
                {/* Country code label */}
                <text
                  x={region.x}
                  y={region.y + (isActive ? 34 : 26)}
                  textAnchor="middle"
                  fill={isActive ? '#fafafa' : '#71717a'}
                  fontSize={isActive ? 11 : 9}
                  fontWeight={isActive ? 600 : 500}
                  className="transition-all duration-300 select-none"
                >
                  {region.countryCode}
                </text>
              </g>
            );
          })}
        </svg>
        
        {/* Region details tooltip */}
        <AnimatePresence>
          {activeRegionData && (
            <motion.div
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: 10 }}
              transition={{ duration: 0.2 }}
              className="absolute top-4 right-4 bg-surface border border-border rounded-lg p-4 min-w-[200px] shadow-card"
            >
              <div className="flex items-center gap-2 mb-3">
                <div
                  className="w-3 h-3 rounded-full"
                  style={{ backgroundColor: getCarbonColor(activeRegionData.carbonIntensity) }}
                />
                <span className="font-medium text-fg">{activeRegionData.name}</span>
                <span className="text-xs text-muted">({activeRegionData.countryCode})</span>
              </div>
              
              <div className="space-y-2 text-sm">
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-2 text-muted">
                    <Zap className="w-3.5 h-3.5" />
                    Carbon
                  </span>
                  <span className="text-fg font-medium">{activeRegionData.carbonIntensity} gCO2/kWh</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-2 text-muted">
                    <Clock className="w-3.5 h-3.5" />
                    Latency
                  </span>
                  <span className="text-fg font-medium">{activeRegionData.latency}ms</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-2 text-muted">
                    <Activity className="w-3.5 h-3.5" />
                    Active Jobs
                  </span>
                  <span className="text-fg font-medium">{activeRegionData.activeJobs}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-2 text-muted">
                    <Server className="w-3.5 h-3.5" />
                    Capacity
                  </span>
                  <span className="text-fg font-medium">{Math.round((activeRegionData.activeJobs / activeRegionData.capacity) * 100)}%</span>
                </div>
              </div>
              
              <div className="mt-3 pt-3 border-t border-border-subtle">
                <p className="text-xs text-muted">{activeRegionData.energySource}</p>
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </div>
  );
}
