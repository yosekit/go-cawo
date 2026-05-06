import { useState, useMemo, useRef, useEffect, useId } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Activity, Zap, Clock, Server, Minimize2 } from "lucide-react";
import { select } from "d3-selection";
import { zoom, zoomIdentity, type ZoomBehavior, ZoomTransform } from "d3-zoom";
import { geoEqualEarth, geoPath, geoInterpolate, geoBounds, type GeoProjection } from "d3-geo";
import { feature, mesh } from "topojson-client";
import type { FeatureCollection, GeoJsonProperties, Geometry } from "geojson";
import type { Topology, GeometryObject } from "topojson-specification";
import countries110m from "world-atlas/countries-110m.json";

const worldTopology = countries110m as unknown as Topology<{ countries: GeometryObject }>;
import type { Region, ServerConnection } from "../types";

interface WorldMapProps {
  regions: Region[];
  connections: ServerConnection[];
  selectedRegion: string | null;
  onRegionSelect: (regionId: string | null) => void;
}

const MAP_W = 800;
const MAP_H = 400;
const MAP_PAD = 2;
const ZOOM_MIN = 1;
const ZOOM_MAX = 8;

function getCarbonColor(intensity: number): string {
  if (intensity < 50) return "#22c55e";
  if (intensity < 100) return "#84cc16";
  if (intensity < 200) return "#eab308";
  if (intensity < 350) return "#f97316";
  return "#ef4444";
}

function getStatusColor(status: string): string {
  switch (status) {
    case "online":
      return "#22c55e";
    case "degraded":
      return "#f59e0b";
    case "offline":
      return "#ef4444";
    default:
      return "#71717a";
  }
}

type LandFc = FeatureCollection<Geometry, GeoJsonProperties>;

function clampZoomTransform(t: ZoomTransform): ZoomTransform {
  const k = Math.max(ZOOM_MIN, Math.min(ZOOM_MAX, t.k));
  const x = Math.max(MAP_W * (1 - k), Math.min(0, t.x));
  const y = Math.max(MAP_H * (1 - k), Math.min(0, t.y));
  return new ZoomTransform(k, x, y);
}

function geoConnectionPath(
  projection: GeoProjection,
  from: { lng: number; lat: number },
  to: { lng: number; lat: number },
  steps = 72
): string {
  const interpolate = geoInterpolate(
    [from.lng, from.lat],
    [to.lng, to.lat]
  );
  const parts: string[] = [];
  for (let i = 0; i <= steps; i++) {
    const p = projection(interpolate(i / steps));
    if (p) parts.push(`${i === 0 ? "M" : "L"}${p[0].toFixed(2)},${p[1].toFixed(2)}`);
  }
  return parts.join("");
}

function useMapProjection(land: LandFc) {
  return useMemo(() => {
    const projection: GeoProjection = geoEqualEarth();
    projection.fitExtent(
      [
        [MAP_PAD, MAP_PAD],
        [MAP_W - MAP_PAD, MAP_H - MAP_PAD],
      ],
      land
    );
    return { projection, path: geoPath(projection) };
  }, [land]);
}

export default function WorldMap({ regions, connections, selectedRegion, onRegionSelect }: WorldMapProps) {
  const uid = useId();
  const [hoveredRegion, setHoveredRegion] = useState<string | null>(null);
  const svgRef = useRef<SVGSVGElement>(null);
  const zoomGRef = useRef<SVGGElement>(null);
  const zoomBehaviorRef = useRef<ZoomBehavior<SVGSVGElement, unknown> | null>(null);

  const activeRegion = selectedRegion || hoveredRegion;
  const activeRegionData = regions.find((r) => r.id === activeRegion);

  const land = useMemo((): LandFc => {
    const fc = feature(worldTopology, worldTopology.objects.countries) as LandFc;
    return {
      type: "FeatureCollection",
      features: fc.features.filter((f) => {
        const b = geoBounds(f);
        return b[0][1] > -58;
      }),
    } as LandFc;
  }, []);

  const { projection, path } = useMapProjection(land);

  const meshD = useMemo(() => {
    const p = path;
    if (!p) return { internal: "", coast: "" };
    const o = worldTopology.objects.countries;
    const intObj = mesh(worldTopology, o, (a, b) => a !== b);
    const cstObj = mesh(worldTopology, o, (a, b) => a === b);
    return {
      internal: p(intObj) ?? "",
      coast: p(cstObj) ?? "",
    };
  }, [path]);

  const projected = useMemo(
    () =>
      regions.map((r) => {
        const q = projection([r.coordinates.lng, r.coordinates.lat]);
        return { region: r, x: q?.[0] ?? 0, y: q?.[1] ?? 0, visible: q != null };
      }),
    [regions, projection]
  );

  const connectionPaths = useMemo(() => {
    return connections
      .map((conn) => {
        const fromR = regions.find((r) => r.id === conn.from);
        const toR = regions.find((r) => r.id === conn.to);
        if (!fromR || !toR) return null;
        const d = geoConnectionPath(
          projection,
          { lng: fromR.coordinates.lng, lat: fromR.coordinates.lat },
          { lng: toR.coordinates.lng, lat: toR.coordinates.lat }
        );
        if (!d) return null;
        return { conn, from: fromR, to: toR, d };
      })
      .filter((c): c is NonNullable<typeof c> => c != null);
  }, [connections, regions, projection]);

  useEffect(() => {
    const el = svgRef.current;
    const inner = zoomGRef.current;
    if (!el || !inner) return;

    const svg = select(el);
    const g = select(inner);
    const z = zoom<SVGSVGElement, unknown>()
      .scaleExtent([ZOOM_MIN, ZOOM_MAX])
      .on("zoom", (ev) => {
        const t = clampZoomTransform(ev.transform);
        g.attr("transform", t.toString());
        if (t.x !== ev.transform.x || t.y !== ev.transform.y || t.k !== ev.transform.k) {
          select(el).call(z.transform, t);
        }
      });

    zoomBehaviorRef.current = z;
    svg.call(z);
    svg.on("dblclick.zoom", null);

    return () => {
      svg.on(".zoom", null);
      zoomBehaviorRef.current = null;
    };
  }, []);

  const handleResetView = () => {
    const el = svgRef.current;
    const z = zoomBehaviorRef.current;
    if (!el || !z) return;
    select(el).call(z.transform, zoomIdentity);
  };

  return (
    <div className="card relative overflow-hidden">
      <div className="card-header flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <h3 className="card-title">Global Infrastructure</h3>
        <div className="flex flex-wrap items-center gap-3 text-xs text-muted">
          <button
            type="button"
            onClick={handleResetView}
            className="inline-flex items-center gap-1.5 rounded-md border border-border bg-surface-alt px-2.5 py-1 text-xs font-medium text-fg transition-colors hover:bg-accent"
            title="Сбросить масштаб"
            aria-label="Сбросить масштаб и сдвиг"
          >
            <Minimize2 className="h-3.5 w-3.5" />
          </button>
          <div className="flex items-center gap-3">
            <span className="flex items-center gap-1.5">
              <span className="h-2 w-2 rounded-full bg-accent" />
              Low CO2
            </span>
            <span className="flex items-center gap-1.5">
              <span className="h-2 w-2 rounded-full bg-warning" />
              Med
            </span>
            <span className="flex items-center gap-1.5">
              <span className="h-2 w-2 rounded-full bg-danger" />
              High
            </span>
          </div>
        </div>
      </div>

      <div className="relative rounded-b-lg border-t border-border-subtle bg-canvas/50">
        <svg
          ref={svgRef}
          viewBox={`0 0 ${MAP_W} ${MAP_H}`}
          className="h-auto w-full cursor-grab select-none active:cursor-grabbing"
          style={{ minHeight: 280 }}
          role="img"
          aria-label="Карта инфраструктуры"
        >
          <defs>
            <filter id={`glow-${uid}`} x="-50%" y="-50%" width="200%" height="200%">
              <feGaussianBlur stdDeviation="2" result="blur" />
              <feMerge>
                <feMergeNode in="blur" />
                <feMergeNode in="SourceGraphic" />
              </feMerge>
            </filter>
            <filter id={`oceanNoise-${uid}`} x="0" y="0" width="100%" height="100%">
              <feTurbulence type="fractalNoise" baseFrequency="0.65" numOctaves="2" result="n" />
              <feColorMatrix
                in="n"
                type="matrix"
                values="0.15 0 0 0 0  0.15 0 0 0 0  0.2 0 0 0 0  0 0 0 0.12 0"
                result="m"
              />
              <feBlend in="SourceGraphic" in2="m" mode="multiply" result="b" />
            </filter>
            <linearGradient id={`oceanBg-${uid}`} x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stopColor="#000000" />
              <stop offset="45%" stopColor="#050506" />
              <stop offset="100%" stopColor="#020203" />
            </linearGradient>
            <radialGradient id={`landHaze-${uid}`} cx="50%" cy="40%" r="75%">
              <stop offset="0%" stopColor="rgb(15 23 18)" stopOpacity="0.4" />
              <stop offset="100%" stopColor="rgb(8 9 10)" stopOpacity="0" />
            </radialGradient>
          </defs>

          <g ref={zoomGRef} style={{ willChange: "transform" }}>
            <rect
              width={MAP_W}
              height={MAP_H}
              fill={`url(#oceanBg-${uid})`}
              filter={`url(#oceanNoise-${uid})`}
            />

            {land.features.map((f, i) => (
              <path
                key={i}
                d={path(f) ?? ""}
                fill="rgba(22, 101, 52, 0.07)"
                stroke="none"
              />
            ))}

            <rect
              width={MAP_W}
              height={MAP_H}
              fill={`url(#landHaze-${uid})`}
              opacity={0.22}
              pointerEvents="none"
            />

            <path
              d={meshD.internal}
              fill="none"
              stroke="rgba(63, 65, 72, 0.55)"
              strokeWidth={0.28}
              strokeLinecap="round"
              strokeLinejoin="round"
            />

            <path
              d={meshD.coast}
              fill="none"
              stroke="rgba(22, 163, 74, 0.38)"
              strokeWidth={0.55}
              strokeLinecap="round"
              strokeLinejoin="round"
            />

            {connectionPaths.map(({ conn, d, from, to }) => {
              const isActive = conn.active && (from.id === activeRegion || to.id === activeRegion);
              return (
                <path
                  key={`${conn.from}-${conn.to}`}
                  d={d}
                  fill="none"
                  stroke={isActive ? "rgba(22, 197, 94, 0.45)" : "rgba(47, 48, 56, 0.55)"}
                  strokeWidth={isActive ? 0.9 : 0.5}
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeDasharray={conn.active ? undefined : "3 4"}
                />
              );
            })}

            {projected.map(({ region, x, y, visible }) => {
              if (!visible) return null;
              const isSelected = region.id === selectedRegion;
              const isHovered = region.id === hoveredRegion;
              const isActive = isSelected || isHovered;
              const carbonColor = getCarbonColor(region.carbonIntensity);
              const statusColor = getStatusColor(region.status);
              return (
                <g
                  key={region.id}
                  className="cursor-pointer"
                  onPointerDown={(e) => e.stopPropagation()}
                  onClick={() => onRegionSelect(isSelected ? null : region.id)}
                  onMouseEnter={() => setHoveredRegion(region.id)}
                  onMouseLeave={() => setHoveredRegion(null)}
                >
                  <circle
                    cx={x}
                    cy={y}
                    r={isActive ? 8.5 : 6}
                    fill={`${carbonColor}12`}
                    stroke={carbonColor}
                    strokeWidth={0.5}
                    filter={isActive ? `url(#glow-${uid})` : undefined}
                  />
                  <circle
                    cx={x}
                    cy={y}
                    r={isActive ? 3.6 : 2.5}
                    fill={carbonColor}
                  />
                  <circle
                    cx={x + (isActive ? 6.5 : 4.2)}
                    cy={y - (isActive ? 6.5 : 4.2)}
                    r={1.1}
                    fill="#0a0a0b"
                    stroke="rgba(39, 39, 42, 0.9)"
                    strokeWidth={0.2}
                  />
                  <circle
                    cx={x + (isActive ? 6.5 : 4.2)}
                    cy={y - (isActive ? 6.5 : 4.2)}
                    r={0.6}
                    fill={statusColor}
                    className={region.status === "online" ? "animate-pulse-slow" : ""}
                  />
                  <text
                    x={x}
                    y={y + (isActive ? 12 : 9)}
                    textAnchor="middle"
                    fill={isActive ? "#e4e4e7" : "#a1a1aa"}
                    fontSize={7.5}
                    fontWeight={isActive ? 600 : 500}
                    className="select-none font-mono tabular-nums"
                    style={{ textShadow: "0 0 2px #000" }}
                  >
                    {region.countryCode}
                  </text>
                </g>
              );
            })}
          </g>
        </svg>
        <AnimatePresence>
          {activeRegionData && (
            <motion.div
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: 10 }}
              transition={{ duration: 0.2 }}
              className="absolute right-3 top-3 z-10 min-w-[200px] rounded-lg border border-border bg-surface/95 p-4 shadow-card backdrop-blur-sm"
            >
              <div className="mb-3 flex items-center gap-2">
                <div
                  className="h-3 w-3 rounded-full"
                  style={{ backgroundColor: getCarbonColor(activeRegionData.carbonIntensity) }}
                />
                <span className="font-medium text-fg">{activeRegionData.name}</span>
                <span className="text-xs text-muted">({activeRegionData.countryCode})</span>
              </div>

              <div className="space-y-2 text-sm">
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-2 text-muted">
                    <Zap className="h-3.5 w-3.5" />
                    Carbon
                  </span>
                  <span className="font-medium text-fg">
                    {activeRegionData.carbonIntensity} gCO2/kWh
                  </span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-2 text-muted">
                    <Clock className="h-3.5 w-3.5" />
                    Latency
                  </span>
                  <span className="font-medium text-fg">{activeRegionData.latency}ms</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-2 text-muted">
                    <Activity className="h-3.5 w-3.5" />
                    Active Jobs
                  </span>
                  <span className="font-medium text-fg">{activeRegionData.activeJobs}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-2 text-muted">
                    <Server className="h-3.5 w-3.5" />
                    Capacity
                  </span>
                  <span className="font-medium text-fg">
                    {Math.round((activeRegionData.activeJobs / activeRegionData.capacity) * 100)}%
                  </span>
                </div>
              </div>

              <div className="mt-3 border-t border-border-subtle pt-3">
                <p className="text-xs text-muted">{activeRegionData.energySource}</p>
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </div>
  );
}
