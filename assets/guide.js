const olderSetupSections = [
  'install-on-your-server', 'share-a-plex-folder', 'if-another-app-uses-port-8080',
  'start-familytv', 'approve-a-video', 'connect-your-phone-and-tv', 'test-a-session',
  'if-setup-gets-stuck', 'set-up-familytv', 'set-it-up-by-hand', 'choosing-a-folder-later',
  'on-a-windows-or-mac-computer', 'if-windows-or-your-mac-warns-you', 'stop-or-remove-familytv',
  'about-the-ffmpeg-download',
]
if (document.body.classList.contains('home') && olderSetupSections.includes(location.hash.slice(1))) {
  location.replace('./setup/' + location.hash)
}
for (const pre of document.querySelectorAll('.manual pre')) {
  pre.tabIndex = 0
  pre.setAttribute('role', 'region')
  pre.setAttribute('aria-label', 'Scrollable code or example')
  const code = pre.querySelector('code')
  if (!code || !navigator.clipboard) continue
  const copy = document.createElement('button')
  copy.type = 'button'
  copy.className = 'copy-command'
  copy.textContent = document.querySelector('nav a[aria-current=page]')?.textContent === 'Setup' ? 'Copy command' : 'Copy text'
  pre.before(copy)
  copy.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(code.textContent.trim())
      copy.textContent = 'Copied'
    } catch {
      pre.focus()
      copy.textContent = 'Select and copy the command'
    }
  })
}
