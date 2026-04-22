/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,ts,jsx,tsx}"],
  theme: {
    extend: {
      colors: {
        canvas: "#000000",
        surface: "#09090b",
        border: "#27272a",
        fg: "#fafafa",
        muted: "#a1a1aa",
        accent: "#18181b",
      },
      borderRadius: {
        DEFAULT: "0.5rem",
      },
    },
  },
  plugins: [],
};
