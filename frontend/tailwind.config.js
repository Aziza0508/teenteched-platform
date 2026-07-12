/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,ts}'],
  theme: {
    extend: {
      colors: {
        bg: '#0A0A0A',
        panel: '#141414',
        panel2: '#1C1C1C',
        line: '#2A2A2A',
        accent: { DEFAULT: '#FFD400', dim: '#C9A800' },
        ink: '#F5F5F3',
        muted: '#9A9A94',
        muted2: '#6E6E68',
        good: '#8BD46A',
        danger: '#FF6B6B',
      },
      fontFamily: {
        sans: ['Manrope', 'system-ui', 'sans-serif'],
        display: ['Archivo', 'Manrope', 'sans-serif'],
      },
      borderRadius: {
        card: '16px',
      },
    },
  },
  plugins: [],
}
