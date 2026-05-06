import { motion } from 'framer-motion';
import { 
  LayoutDashboard, 
  Globe, 
  Layers, 
  ScrollText, 
  BarChart3,
  Server,
  Settings,
  HelpCircle,
  Leaf
} from 'lucide-react';
import type { NavSection } from '../types';

interface SidebarProps {
  activeSection: NavSection;
  onSectionChange: (section: NavSection) => void;
}

const navItems: { id: NavSection; label: string; icon: typeof LayoutDashboard }[] = [
  { id: 'dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { id: 'regions', label: 'Regions', icon: Globe },
  { id: 'jobs', label: 'Jobs', icon: Layers },
  { id: 'logs', label: 'Logs', icon: ScrollText },
  { id: 'analytics', label: 'Analytics', icon: BarChart3 },
  { id: 'k8s', label: 'Kubernetes', icon: Server },
];

export default function Sidebar({ activeSection, onSectionChange }: SidebarProps) {
  return (
    <aside className="sidebar">
      {/* Header */}
      <div className="sidebar-header">
        <div className="sidebar-logo">
          <Leaf className="w-5 h-5 text-accent" />
        </div>
        <div className="sidebar-brand">
          <h1 className="sidebar-title">CAWO</h1>
          <span className="sidebar-subtitle">Carbon-Aware Orchestration</span>
        </div>
      </div>
      
      {/* Navigation */}
      <nav className="sidebar-nav">
        <div className="nav-section">
          <span className="nav-label">Main</span>
          {navItems.map(item => {
            const Icon = item.icon;
            const isActive = activeSection === item.id;
            
            return (
              <motion.button
                key={item.id}
                onClick={() => onSectionChange(item.id)}
                className={`nav-item w-full text-left ${isActive ? 'active' : ''}`}
                whileHover={{ x: 2 }}
                whileTap={{ scale: 0.98 }}
              >
                <Icon className="nav-item-icon" />
                <span>{item.label}</span>
                {isActive && (
                  <motion.div
                    layoutId="activeIndicator"
                    className="ml-auto w-1.5 h-1.5 rounded-full bg-accent"
                    transition={{ type: 'spring', stiffness: 500, damping: 30 }}
                  />
                )}
              </motion.button>
            );
          })}
        </div>
      </nav>
      
      {/* Footer */}
      <div className="sidebar-footer">
        <button className="nav-item w-full text-left">
          <Settings className="nav-item-icon" />
          <span>Settings</span>
        </button>
        <button className="nav-item w-full text-left">
          <HelpCircle className="nav-item-icon" />
          <span>Documentation</span>
        </button>
        
        <div className="mt-4 pt-4 border-t border-border-subtle">
          <div className="flex items-center gap-2 px-3">
            <div className="status-dot online" />
            <span className="text-xs text-muted">All systems operational</span>
          </div>
        </div>
      </div>
    </aside>
  );
}
