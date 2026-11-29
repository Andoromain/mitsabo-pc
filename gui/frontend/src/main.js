import { createApp } from 'vue'
import 'vuetify/styles'
import '@mdi/font/css/materialdesignicons.css'
import { createVuetify } from 'vuetify'
import { fr } from 'vuetify/locale'
import VueApexCharts from 'vue3-apexcharts'
import App from './App.vue'
import { init } from './api'
import { startStore } from './store'

const vuetify = createVuetify({
  locale: { locale: 'fr', messages: { fr } },
  theme: {
    defaultTheme: 'mitsabo',
    themes: {
      mitsabo: {
        dark: true,
        colors: {
          background: '#11131a',
          surface: '#1a1d27',
          'surface-variant': '#262a38',
          'surface-bright': '#222634',
          'on-surface-variant': '#dfe3ec',
          primary: '#4f8cff',
          secondary: '#22c3a6',
          error: '#ef5350',
          warning: '#ffb547',
          info: '#4fc3f7',
          success: '#4caf7a',
        },
      },
    },
  },
  defaults: {
    VCard: { rounded: 'lg', border: true, flat: true },
    VBtn: { rounded: 'lg', class: 'text-none font-weight-medium' },
    VChip: { rounded: 'lg' },
    VTextField: { variant: 'outlined', density: 'comfortable' },
    VSelect: { variant: 'outlined', density: 'comfortable' },
    VCombobox: { variant: 'outlined', density: 'comfortable' },
    VTextarea: { variant: 'outlined', density: 'comfortable' },
    VDataTable: { density: 'comfortable', hover: true },
  },
})

init().then(() => {
  startStore()
  createApp(App).use(vuetify).use(VueApexCharts).mount('#app')
})
