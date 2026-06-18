/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        'gh-bg': '#f6f8fa',
        'gh-surface': '#ffffff',
        'gh-border': '#d0d7de',
        'gh-text': '#1a1f36',
        'gh-muted': '#656d76',
        'gh-accent': '#0969da',
        'gh-accent-hover': '#0550ae',
        'gh-success': '#1a7f37',
        'gh-danger': '#cf222e',
        'gh-warning': '#9a6700',
      },
      borderRadius: { 'gh': '6px' },
    }
  }
}
