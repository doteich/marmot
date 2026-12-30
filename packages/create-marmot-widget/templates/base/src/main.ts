import { createApp } from 'vue'
// Install the dev-only SDK bridge BEFORE anything imports a widget, so widgets
// can read `window.__MARMOT_SDK__` at module scope or during setup.
import './dev/marmot-sdk-shim'
import { createOnyx } from 'sit-onyx'
import 'sit-onyx/style.css'
import './dev/marmot-theme.css'
import App from './App.vue'

const app = createApp(App)
app.use(createOnyx({}))
app.mount('#app')
