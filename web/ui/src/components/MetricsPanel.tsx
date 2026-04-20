import { useState } from "react";
import { motion } from "framer-motion";
import { fetchMetricsSample } from "../api";

export function MetricsPanel() {
  const [text, setText] = useState("");
  const [msg, setMsg] = useState("");

  const load = () => {
    setMsg("");
    setText("…");
    fetchMetricsSample()
      .then(setText)
      .catch((e: Error) => {
        setMsg(e.message);
        setText("");
      });
  };

  return (
    <motion.section
      className="section"
      id="metrics"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="section-head">
        <h2 className="section-title">Метрики</h2>
        <p className="section-purpose">
          Срез счётчиков Prometheus (
          <a href="/metrics" target="_blank" rel="noopener noreferrer">
            полный экспорт
          </a>
          ).
        </p>
      </div>
      <div className="panel">
        <button type="button" className="btn" onClick={load}>
          Загрузить
        </button>
        <span className={`form-msg ${msg ? "err" : ""}`}>{msg}</span>
        <pre className="log-pre">{text}</pre>
      </div>
    </motion.section>
  );
}
