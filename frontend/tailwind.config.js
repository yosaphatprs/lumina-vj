import daisyui from 'daisyui'

/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts}'],
  theme: {
    extend: {
      fontFamily: {
        serifRetro: ['"Instrument Serif"', 'Georgia', 'serif'],
        sansClean: ['"Plus Jakarta Sans"', 'system-ui', 'sans-serif']
      }
    }
  },
  plugins: [daisyui],
  daisyui: {
    themes: ['night']
  }
}
