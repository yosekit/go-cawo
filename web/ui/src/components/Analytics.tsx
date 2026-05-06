import { useMemo } from 'react';
import { motion } from 'framer-motion';
import { 
  TrendingUp, 
  TrendingDown, 
  Leaf, 
  DollarSign, 
  Target,
  BarChart3,
  ArrowUpRight,
  ArrowDownRight
} from 'lucide-react';
import { 
  Chart as ChartJS, 
  CategoryScale, 
  LinearScale, 
  PointElement, 
  LineElement, 
  BarElement,
  ArcElement,
  Title, 
  Tooltip, 
  Legend,
  Filler
} from 'chart.js';
import { Line, Bar, Doughnut } from 'react-chartjs-2';
import { formatCO2 } from '../mockData';
import { useAnalyticsData, useDashboardData, useJobsData } from '../dataLayer';

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  ArcElement,
  Title,
  Tooltip,
  Legend,
  Filler
);

const chartOptions = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      display: false,
    },
    tooltip: {
      backgroundColor: '#18181b',
      borderColor: '#27272a',
      borderWidth: 1,
      titleColor: '#fafafa',
      bodyColor: '#a1a1aa',
      padding: 12,
      cornerRadius: 8,
    },
  },
  scales: {
    x: {
      grid: {
        color: '#1f1f23',
        drawBorder: false,
      },
      ticks: {
        color: '#71717a',
        font: { size: 11 },
      },
    },
    y: {
      grid: {
        color: '#1f1f23',
        drawBorder: false,
      },
      ticks: {
        color: '#71717a',
        font: { size: 11 },
      },
    },
  },
};

function StatCard({ 
  title, 
  value, 
  subtitle, 
  icon: Icon, 
  trend, 
  color 
}: {
  title: string;
  value: string;
  subtitle?: string;
  icon: typeof Leaf;
  trend?: { value: number; positive: boolean };
  color: 'accent' | 'info' | 'warning';
}) {
  const colorClasses = {
    accent: { bg: 'bg-accent/10', border: 'border-accent/20', text: 'text-accent' },
    info: { bg: 'bg-info/10', border: 'border-info/20', text: 'text-info' },
    warning: { bg: 'bg-warning/10', border: 'border-warning/20', text: 'text-warning' },
  };
  const styles = colorClasses[color];
  
  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      className="card"
    >
      <div className="flex items-start justify-between mb-4">
        <div className={`w-10 h-10 rounded-lg ${styles.bg} border ${styles.border} flex items-center justify-center`}>
          <Icon className={`w-5 h-5 ${styles.text}`} />
        </div>
        {trend && (
          <div className={`flex items-center gap-1 text-sm ${trend.positive ? 'text-accent' : 'text-danger'}`}>
            {trend.positive ? <ArrowUpRight className="w-4 h-4" /> : <ArrowDownRight className="w-4 h-4" />}
            {trend.value}%
          </div>
        )}
      </div>
      <p className="text-sm text-muted">{title}</p>
      <p className="text-2xl font-semibold text-fg mt-1">{value}</p>
      {subtitle && <p className="text-xs text-muted mt-1">{subtitle}</p>}
    </motion.div>
  );
}

export default function Analytics() {
  const { analytics, loading, error } = useAnalyticsData();
  const { jobs } = useJobsData();
  const { regions } = useDashboardData();
  
  // Carbon trend chart data
  const carbonTrendData = useMemo(() => ({
    labels: analytics.carbonTrend.slice(-14).map(p => {
      const date = new Date(p.timestamp);
      return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
    }),
    datasets: [
      {
        label: 'CO2 Saved (kg)',
        data: analytics.carbonTrend.slice(-14).map(p => p.value),
        borderColor: '#22c55e',
        backgroundColor: 'rgba(34, 197, 94, 0.1)',
        fill: true,
        tension: 0.4,
        pointRadius: 0,
        pointHoverRadius: 6,
        pointHoverBackgroundColor: '#22c55e',
        pointHoverBorderColor: '#fafafa',
        pointHoverBorderWidth: 2,
      },
    ],
  }), [analytics.carbonTrend]);
  
  // Carbon by region chart data
  const carbonByRegionData = useMemo(() => ({
    labels: analytics.carbonByRegion.map(r => r.region),
    datasets: [
      {
        label: 'CO2 Saved (kg)',
        data: analytics.carbonByRegion.map(r => r.value),
        backgroundColor: [
          'rgba(34, 197, 94, 0.8)',
          'rgba(34, 197, 94, 0.7)',
          'rgba(34, 197, 94, 0.6)',
          'rgba(34, 197, 94, 0.5)',
          'rgba(34, 197, 94, 0.4)',
          'rgba(34, 197, 94, 0.3)',
          'rgba(34, 197, 94, 0.2)',
        ],
        borderColor: '#111113',
        borderWidth: 1,
        borderRadius: 4,
      },
    ],
  }), [analytics.carbonByRegion]);
  
  // Jobs by status chart data
  const jobsByStatusData = useMemo(() => ({
    labels: analytics.jobsByStatus.map(j => j.status.charAt(0).toUpperCase() + j.status.slice(1)),
    datasets: [
      {
        data: analytics.jobsByStatus.map(j => j.count),
        backgroundColor: [
          '#22c55e', // completed
          '#3b82f6', // running
          '#71717a', // pending
          '#ef4444', // failed
        ],
        borderColor: '#111113',
        borderWidth: 2,
      },
    ],
  }), [analytics.jobsByStatus]);
  
  // Top performing regions
  const topRegions = [...regions]
    .sort((a, b) => a.carbonIntensity - b.carbonIntensity)
    .slice(0, 5);
  
  return (
    <div className="space-y-6">
      {/* Header */}
      <motion.div
        initial={{ opacity: 0, y: -10 }}
        animate={{ opacity: 1, y: 0 }}
        className="flex items-center justify-between"
      >
        <div>
          <h1 className="text-2xl font-semibold text-fg tracking-tight">Analytics</h1>
          <p className="text-sm text-muted mt-1">Carbon savings and performance insights</p>
        </div>
        <div className="tabs">
          <button className="tab active">Last 30 days</button>
          <button className="tab">Last 90 days</button>
          <button className="tab">All time</button>
        </div>
      </motion.div>
      {error && <p className="text-sm text-danger">{error}</p>}
      {loading && <p className="text-sm text-muted">Loading analytics...</p>}
      
      {/* Key Metrics */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title="Total CO2 Saved"
          value={formatCO2(analytics.carbonByRegion.reduce((s, r) => s + r.value, 0))}
          subtitle="This month"
          icon={Leaf}
          trend={{ value: 23, positive: true }}
          color="accent"
        />
        <StatCard
          title="Cost Savings"
          value={`$${analytics.costSavings.toLocaleString()}`}
          subtitle="From carbon optimization"
          icon={DollarSign}
          trend={{ value: 12, positive: true }}
          color="info"
        />
        <StatCard
          title="Efficiency Score"
          value={`${analytics.efficiencyScore}%`}
          subtitle="Overall system efficiency"
          icon={Target}
          trend={{ value: 3, positive: true }}
          color="accent"
        />
        <StatCard
          title="Avg Job Duration"
          value="2.4h"
          subtitle="Optimized scheduling"
          icon={TrendingDown}
          trend={{ value: 8, positive: true }}
          color="warning"
        />
      </div>
      
      {/* Charts Row */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Carbon Trend - spans 2 columns */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.1 }}
          className="lg:col-span-2 card"
        >
          <div className="flex items-center justify-between mb-6">
            <div>
              <h3 className="font-medium text-fg">Carbon Savings Trend</h3>
              <p className="text-xs text-muted mt-1">Daily CO2 savings over time</p>
            </div>
            <div className="flex items-center gap-2 text-sm">
              <TrendingUp className="w-4 h-4 text-accent" />
              <span className="text-accent">+23% vs last period</span>
            </div>
          </div>
          <div className="h-64">
            <Line data={carbonTrendData} options={chartOptions} />
          </div>
        </motion.div>
        
        {/* Jobs by Status */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.2 }}
          className="card"
        >
          <div className="mb-6">
            <h3 className="font-medium text-fg">Jobs Distribution</h3>
            <p className="text-xs text-muted mt-1">By status</p>
          </div>
          <div className="h-48 flex items-center justify-center">
            <Doughnut 
              data={jobsByStatusData} 
              options={{
                ...chartOptions,
                cutout: '65%',
                plugins: {
                  ...chartOptions.plugins,
                  legend: {
                    display: true,
                    position: 'bottom' as const,
                    labels: {
                      color: '#a1a1aa',
                      padding: 16,
                      usePointStyle: true,
                      pointStyle: 'circle',
                    },
                  },
                },
              }} 
            />
          </div>
        </motion.div>
      </div>
      
      {/* Second Row */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Carbon by Region */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.3 }}
          className="card"
        >
          <div className="flex items-center justify-between mb-6">
            <div>
              <h3 className="font-medium text-fg">CO2 Saved by Region</h3>
              <p className="text-xs text-muted mt-1">Top contributing regions</p>
            </div>
            <BarChart3 className="w-5 h-5 text-muted" />
          </div>
          <div className="h-64">
            <Bar 
              data={carbonByRegionData} 
              options={{
                ...chartOptions,
                indexAxis: 'y' as const,
              }} 
            />
          </div>
        </motion.div>
        
        {/* Top Performing Regions */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.4 }}
          className="card"
        >
          <div className="flex items-center justify-between mb-6">
            <div>
              <h3 className="font-medium text-fg">Greenest Regions</h3>
              <p className="text-xs text-muted mt-1">Lowest carbon intensity</p>
            </div>
            <Leaf className="w-5 h-5 text-accent" />
          </div>
          <div className="space-y-4">
            {topRegions.map((region, i) => (
              <div key={region.id} className="flex items-center gap-4">
                <div className={`w-8 h-8 rounded-lg flex items-center justify-center text-sm font-semibold ${
                  i === 0 ? 'bg-accent/20 text-accent' : 'bg-surface-alt text-muted-fg'
                }`}>
                  {i + 1}
                </div>
                <div className="flex-1">
                  <div className="flex items-center justify-between mb-1">
                    <span className="text-sm font-medium text-fg">{region.name}</span>
                    <span className="text-sm text-accent">{region.carbonIntensity} gCO2/kWh</span>
                  </div>
                  <div className="w-full h-1.5 bg-surface-alt rounded-full overflow-hidden">
                    <motion.div
                      className="h-full bg-accent rounded-full"
                      initial={{ width: 0 }}
                      animate={{ width: `${100 - (region.carbonIntensity / 5)}%` }}
                      transition={{ duration: 0.5, delay: i * 0.1 }}
                    />
                  </div>
                </div>
              </div>
            ))}
          </div>
        </motion.div>
      </div>
      
      {/* Insights */}
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.5 }}
        className="card bg-accent/5 border-accent/20"
      >
        <div className="flex items-start gap-4">
          <div className="w-10 h-10 rounded-lg bg-accent/10 border border-accent/20 flex items-center justify-center shrink-0">
            <TrendingUp className="w-5 h-5 text-accent" />
          </div>
          <div>
            <h3 className="font-medium text-fg mb-1">Carbon Optimization Insight</h3>
            <p className="text-sm text-muted-fg leading-relaxed">
              By routing {jobs.filter(j => j.status === 'running').length} active jobs through low-carbon regions, 
              you&apos;ve saved approximately <span className="text-accent font-medium">{formatCO2(analytics.carbonByRegion.reduce((s, r) => s + r.value, 0))}</span> of CO2 emissions this month. 
              This is equivalent to planting <span className="text-accent font-medium">42 trees</span> or driving 
              <span className="text-accent font-medium"> 3,400 fewer kilometers</span> in a car.
            </p>
          </div>
        </div>
      </motion.div>
    </div>
  );
}
