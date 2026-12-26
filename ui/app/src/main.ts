import { mount } from 'svelte';
import './lib/tokens.css';
import './lib/themes.css';
import './lib/base.css';
import './lib/looks.css';
import './lib/awake.svelte';
import App from './App.svelte';

export default mount(App, { target: document.getElementById('app') as HTMLElement });
