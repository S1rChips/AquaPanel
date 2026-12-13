/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        aqua: {
          primary: '#00E5D4',
          secondary: '#00B8D9',
          accent: '#18F0C8',
          bg: '#080D14',
          surface: '#101923',
          elevated: '#16232F',
          border: '#203642',
          text: '#F0FAFA',
          muted: '#8499A5',
        },
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'ui-monospace', 'monospace'],
      },
      boxShadow: {
        aqua: '0 0 24px -8px rgba(0,229,212,0.35)',
        card: '0 1px 0 0 rgba(255,255,255,0.04) inset, 0 8px 24px -12px rgba(0,0,0,0.6)',
      },
      backgroundImage: {
        'aqua-gradient': 'linear-gradient(135deg, #00E5D4 0%, #00B8D9 100%)',
        'aqua-radial': 'radial-gradient(1200px 600px at 20% -10%, rgba(0,229,212,0.10), transparent 60%)',
      },
      animation: {
        'pulse-slow': 'pulse 3s cubic-bezier(0.4,0,0.6,1) infinite',
        'fade-in': 'fadeIn 0.3s ease-out',
        'slide-up': 'slideUp 0.3s ease-out',
      },
      keyframes: {
        fadeIn: { '0%': { opacity: '0' }, '100%': { opacity: '1' } },
        slideUp: { '0%': { opacity: '0', transform: 'translateY(8px)' }, '100%': { opacity: '1', transform: 'translateY(0)' } },
      },
    },
  },
  plugins: [],
};
