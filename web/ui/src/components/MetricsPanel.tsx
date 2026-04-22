import { useState } from "react";
import { motion } from "framer-motion";
import { fetchMetricsSample } from "../api";

const btn =
  "inline-flex items-center justify-center rounded-md border border-border border-t border-t-white/10 bg-gradient-to-b from-white/[0.08] to-white/[0.02] px-4 py-2 text-sm font-medium leading-relaxed text-fg transition-colors hover:bg-accent";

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
      className="mb-12 scroll-mt-8"
      id="metrics"
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-60px" }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
    >
      <div className="mb-5">
        <h2 className="mb-1 text-xl font-semibold tracking-[-0.02em] text-fg">Метрики</h2>
        <p className="m-0 text-[0.95rem] leading-relaxed text-muted">
          Срез счётчиков Prometheus (
          <a
            href="/metrics"
            target="_blank"
            rel="noopener noreferrer"
            className="rounded-md px-0.5 text-muted transition-colors hover:bg-accent hover:no-underline hover:text-fg"
          >
            полный экспорт
          </a>
          ).
        </p>
      </div>
      <div className="rounded-lg border border-border bg-surface p-5">
        <div className="mb-4 flex flex-wrap items-center gap-3">
          <button type="button" className={btn} onClick={load}>
            Загрузить
          </button>
          <span className={`text-sm leading-relaxed ${msg ? "text-red-400" : "text-muted"}`}>{msg}</span>
        </div>
        <pre className="m-0 max-h-[360px] overflow-auto whitespace-pre-wrap break-words rounded-lg border border-border bg-black p-4 font-mono text-[0.78rem] leading-relaxed text-fg">{text}</pre>
      </div>
    </motion.section>
  );
}
