import tailwindcss from '@tailwindcss/vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';

// https://vite.dev/config/
const base = process.env.PUBLIC_BASE_PATH ?? '/';

export default defineConfig({
  base,
  resolve: process.env.VITEST ? { conditions: ["browser"] } : undefined,
  plugins: [tailwindcss(), svelte()],
});
