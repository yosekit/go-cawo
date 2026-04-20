import { useState } from "react";
import { motion } from "framer-motion";
import { Overview } from "./components/Overview";
import { JobsPanel } from "./components/JobsPanel";
import { RecommendPanel } from "./components/RecommendPanel";
import { MetricsPanel } from "./components/MetricsPanel";
import { K8sPanel } from "./components/K8sPanel";

const nav = [
  { href: "#overview", label: "Обзор" },
  { href: "#api-jobs", label: "Задачи в БД" },
  { href: "#recommend", label: "Подбор региона" },
  { href: "#metrics", label: "Метрики API" },
  { href: "#k8s-wrap", label: "Kubernetes" },
];

export default function App() {
  const [statsTick, setStatsTick] = useState(0);

  return (
    <div className="app-shell">
      <motion.aside
        className="aside"
        initial={{ x: -24, opacity: 0 }}
        animate={{ x: 0, opacity: 1 }}
        transition={{ duration: 0.45, ease: [0.22, 1, 0.36, 1] }}
        aria-label="Навигация"
      >
        <p className="brand-title">CAWO</p>
        <p className="brand-tag">Carbon-aware orchestration — панель управления</p>

        <div className="nav-label">Работа с нагрузкой</div>
        {nav.slice(0, 3).map((item) => (
          <a key={item.href} className="nav-link" href={item.href}>
            {item.label}
          </a>
        ))}

        <div className="nav-label">Наблюдение и кластер</div>
        {nav.slice(3).map((item) => (
          <a key={item.href} className="nav-link" href={item.href}>
            {item.label}
          </a>
        ))}

        <div className="aside-foot">
          <a href="/swagger/" target="_blank" rel="noopener noreferrer">
            Swagger
          </a>
          <a href="/api/v1/docs" target="_blank" rel="noopener noreferrer">
            OpenAPI (YAML)
          </a>
        </div>
      </motion.aside>

      <main className="main">
        <motion.header
          className="page-head"
          initial={{ opacity: 0, y: 12 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.1, duration: 0.4 }}
        >
          <h1>Панель CAWO</h1>
          <p className="page-lead">
            Статистика из базы, планирование по углеродной интенсивности и при включённой интеграции —
            управление CAWOJob в Kubernetes.
          </p>
        </motion.header>

        <Overview onTick={statsTick} />
        <JobsPanel onJobsChanged={() => setStatsTick((t) => t + 1)} />
        <RecommendPanel />
        <MetricsPanel />
        <K8sPanel />
      </main>
    </div>
  );
}
