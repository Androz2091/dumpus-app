/// <reference types="vite/client" />

interface Window {
    /** Umami's script (`index.html`). Missing when a blocker stops it. */
    umami?: { track: (event: string) => void };
}
