import { createApp } from 'vue';
import './style.css';
import App from './App.vue';
import { createPinia } from 'pinia';
import PrimeVue from 'primevue/config';
import Aura from '@primeuix/themes/aura';
import { router } from './router.ts';

import './style.css'

const pinia = createPinia()
const app = createApp(App);

app.use(pinia);
app.use(router)
app.use(PrimeVue, {
  theme: {
    preset: Aura,
    options: {
      darkModeSelector: false,
      prefix: 'p',
    }
  }
});
app.mount('#app');
