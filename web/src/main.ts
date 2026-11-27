import { mount } from 'svelte';
import '@xyflow/svelte/dist/style.css';
import '@xterm/xterm/css/xterm.css';
import './app.css';
import App from './App.svelte';
import { initWebPolyfills } from './lib/utils/polyfills';

initWebPolyfills();

const app = mount(App, {
  target: document.getElementById('app')!
});

export default app;
