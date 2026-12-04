/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ["./web/templates/**/*.templ"],
  theme: {
    extend: {}
  },
  corePlugins: {
    preflight: false
  }
};
