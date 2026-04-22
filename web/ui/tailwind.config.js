/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,ts,jsx,tsx}"],
  theme: {
    extend: {
      colors: {
        canvas: "#0a0a0b",
        surface: "#111113",
        "surface-alt": "#18181b",
        border: "#27272a",
        "border-subtle": "#1f1f23",
        fg: "#fafafa",
        muted: "#71717a",
        "muted-fg": "#a1a1aa",
        accent: "#22c55e",
        "accent-muted": "#16a34a",
        "accent-subtle": "rgba(34, 197, 94, 0.1)",
        warning: "#f59e0b",
        "warning-subtle": "rgba(245, 158, 11, 0.1)",
        danger: "#ef4444",
        "danger-subtle": "rgba(239, 68, 68, 0.1)",
        info: "#3b82f6",
        "info-subtle": "rgba(59, 130, 246, 0.1)",
      },
      fontFamily: {
        sans: ['"Inter"', 'system-ui', 'sans-serif'],
        mono: ['"JetBrains Mono"', '"Fira Code"', 'monospace'],
      },
      borderRadius: {
        DEFAULT: "0.5rem",
        lg: "0.75rem",
        xl: "1rem",
      },
      boxShadow: {
        glow: "0 0 20px rgba(34, 197, 94, 0.15)",
        "glow-sm": "0 0 10px rgba(34, 197, 94, 0.1)",
        card: "0 1px 3px rgba(0, 0, 0, 0.3), 0 1px 2px rgba(0, 0, 0, 0.2)",
      },
      animation: {
        "pulse-slow": "pulse 3s ease-in-out infinite",
        "fade-in": "fadeIn 0.3s ease-out",
        "slide-up": "slideUp 0.3s ease-out",
      },
      keyframes: {
        fadeIn: {
          "0%": { opacity: "0" },
          "100%": { opacity: "1" },
        },
        slideUp: {
          "0%": { opacity: "0", transform: "translateY(10px)" },
          "100%": { opacity: "1", transform: "translateY(0)" },
        },
      },
    },
  },
  plugins: [],
};
