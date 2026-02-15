import type { Config } from 'tailwindcss'

const config: Config = {
  content: [
    './app/**/*.{js,ts,jsx,tsx,mdx}',
    './components/**/*.{js,ts,jsx,tsx,mdx}',
  ],
  theme: {
    extend: {
      colors: {
        // Primary background colors
        slate: {
          950: '#0f172a',
          900: '#1e293b',
          800: '#334155',
          700: '#475569',
          400: '#94a3b8',
          300: '#cbd5e1',
          100: '#e2e8f0',
        },
        // Accent colors
        amber: {
          400: '#f59e0b',
          600: '#d97706',
        },
      },
    },
  },
  plugins: [],
}

export default config
