/** @type {import('tailwindcss').Config} */

export default {
  darkMode: "class",
  content: ["./index.html", "./src/**/*.{js,ts,vue}"],
  theme: {
    container: {
      center: true,
    },
    extend: {
      colors: {
        primary: '#E63946',
        secondary: '#FF9F1C',
        cream: '#F8F4E3',
        dark: '#2B2D42',
      },
      borderRadius: {
        '2xl': '16px',
      },
    },
  },
  plugins: [],
};
