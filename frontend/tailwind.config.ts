import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./src/pages/**/*.{js,ts,jsx,tsx,mdx}",
    "./src/components/**/*.{js,ts,jsx,tsx,mdx}",
    "./src/app/**/*.{js,ts,jsx,tsx,mdx}",
  ],
  theme: {
    extend: {
      colors: {
        ivory: "#FAF8F5",
        vyapar: {
          navy: "#162A45",
          indigo: "#1E3A5F",
          saffron: "#EA580C",
          marigold: "#F59E0B",
          emerald: "#059669",
          sand: "#F3EFE8",
          border: "#E5E0D8",
        },
      },
      fontFamily: {
        sans: [
          "Inter",
          "Segoe UI",
          "Noto Sans Devanagari",
          "Nirmala UI",
          "system-ui",
          "sans-serif",
        ],
        mono: [
          "JetBrains Mono",
          "Cascadia Code",
          "Consolas",
          "monospace",
        ],
      },
    },
  },
  plugins: [],
};

export default config;
