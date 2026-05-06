import { useState } from "react";
import { AnimatePresence, motion } from "framer-motion";
import Sidebar from "./components/Sidebar";
import Dashboard from "./components/Dashboard";
import Regions from "./components/Regions";
import Jobs from "./components/Jobs";
import Logs from "./components/Logs";
import Analytics from "./components/Analytics";
import { K8sPanel } from "./components/K8sPanel";
import type { NavSection } from "./types";

const pageVariants = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0 },
  exit: { opacity: 0, y: -10 },
};

export default function App() {
  const [activeSection, setActiveSection] = useState<NavSection>("dashboard");

  const renderContent = () => {
    switch (activeSection) {
      case "dashboard":
        return <Dashboard />;
      case "regions":
        return <Regions />;
      case "jobs":
        return <Jobs />;
      case "logs":
        return <Logs />;
      case "analytics":
        return <Analytics />;
      case "k8s":
        return <K8sPanel />;
      default:
        return <Dashboard />;
    }
  };

  return (
    <div className="app-shell">
      <Sidebar activeSection={activeSection} onSectionChange={setActiveSection} />
      
      <main className="main-content">
        {/* Header */}
        <header className="header">
          <div className="flex items-center gap-4">
            <h2 className="header-title capitalize">{activeSection}</h2>
          </div>
          <div className="header-actions">
            <div className="flex items-center gap-2 text-sm">
              <span className="status-dot online" />
              <span className="text-muted-fg">All systems operational</span>
            </div>
          </div>
        </header>
        
        {/* Page Content */}
        <div className="page-content">
          <AnimatePresence mode="wait">
            <motion.div
              key={activeSection}
              variants={pageVariants}
              initial="initial"
              animate="animate"
              exit="exit"
              transition={{ duration: 0.2 }}
              className="h-full"
            >
              {renderContent()}
            </motion.div>
          </AnimatePresence>
        </div>
      </main>
    </div>
  );
}
