// The child's screen as an app. It keeps no videos, lists or personal data
// offline: when the family computer can't be reached it shows a calm notice.
self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', event => event.waitUntil(self.clients.claim()))
self.addEventListener('fetch', event => {
  const url = new URL(event.request.url)
  if (event.request.mode !== 'navigate' || url.origin !== self.location.origin || url.pathname !== '/watch') return
  event.respondWith(fetch(event.request).catch(() => new Response(
    '<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Montessori</title><style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#1d1640;color:#fff8e9;font:1.2rem system-ui,sans-serif;text-align:center}a{color:#ffd36e}</style><main><h1>Montessori can’t reach the family computer</h1><p>Check that the computer is on and this screen is on the same Wi‑Fi.</p><a href="/watch">Try again</a></main></html>',
    {headers:{'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'}}
  )))
})
