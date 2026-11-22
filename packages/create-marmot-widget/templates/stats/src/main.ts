import { createApp } from 'vue'
// Install the dev-only SDK bridge BEFORE anything imports a widget, so widgets
// can read `window.__MARMOT_SDK__` at module scope or during setup.
import './dev/marmot-sdk-shim'
import App from './App.vue'
import './dev/marmot-theme.css'

createApp(App).mount('#app')
