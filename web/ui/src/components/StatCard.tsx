import { motion } from 'framer-motion';
import type { LucideIcon } from 'lucide-react';

interface StatCardProps {
  title: string;
  value: string | number;
  subtitle?: string;
  icon: LucideIcon;
  trend?: {
    value: number;
    label: string;
    positive?: boolean;
  };
  color?: 'accent' | 'warning' | 'danger' | 'info';
  delay?: number;
}

const colorStyles = {
  accent: {
    bg: 'bg-accent/10',
    text: 'text-accent',
    border: 'border-accent/20',
  },
  warning: {
    bg: 'bg-warning/10',
    text: 'text-warning',
    border: 'border-warning/20',
  },
  danger: {
    bg: 'bg-danger/10',
    text: 'text-danger',
    border: 'border-danger/20',
  },
  info: {
    bg: 'bg-info/10',
    text: 'text-info',
    border: 'border-info/20',
  },
};

export default function StatCard({
  title,
  value,
  subtitle,
  icon: Icon,
  trend,
  color = 'accent',
  delay = 0,
}: StatCardProps) {
  const styles = colorStyles[color];
  
  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.4, delay }}
      className="stat-card"
    >
      <div className="flex items-start justify-between">
        <div className={`stat-icon ${styles.bg} border ${styles.border}`}>
          <Icon className={`w-5 h-5 ${styles.text}`} />
        </div>
        {trend && (
          <div className={`card-trend ${trend.positive !== false ? 'positive' : 'negative'}`}>
            <span>{trend.positive !== false ? '+' : ''}{trend.value}%</span>
            <span className="text-muted">{trend.label}</span>
          </div>
        )}
      </div>
      
      <div className="mt-4">
        <p className="card-title">{title}</p>
        <p className="card-value mt-1">{value}</p>
        {subtitle && (
          <p className="text-xs text-muted mt-1">{subtitle}</p>
        )}
      </div>
    </motion.div>
  );
}
