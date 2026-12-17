const olderSetupSections = [
  'install-on-your-server', 'share-a-plex-folder', 'if-another-app-uses-port-8080',
  'start-montessori', 'approve-a-video', 'connect-your-phone-and-tv', 'test-a-session',
  'if-setup-gets-stuck', 'set-up-montessori', 'set-it-up-by-hand', 'choosing-a-folder-later',
  'on-a-windows-or-mac-computer', 'if-windows-or-your-mac-warns-you', 'stop-or-remove-montessori',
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

const methodGuides = Array.from(document.querySelectorAll('.method-guide'))
if (methodGuides.length && typeof HTMLDialogElement !== 'undefined' &&
    typeof HTMLDialogElement.prototype.showModal === 'function') {
  const popup = document.createElement('dialog')
  popup.className = 'method-popup'
  popup.innerHTML = '<form method="dialog" class="popup-top"><button aria-label="Close setup instructions" autofocus>Close</button></form><div class="popup-body"></div>'
  document.querySelector('main').append(popup)
  const body = popup.querySelector('.popup-body')
  let current, spot, returnTo
  function restore() {
    if (!current) return
    current.hidden = true
    spot.replaceWith(current)
    current = null
  }
  function show(guide, trigger, target = null) {
    if (!popup.open) returnTo = trigger || document.querySelector('[data-method="' + guide.id + '"]')
    restore()
    current = guide
    spot = document.createComment('Guide position')
    guide.replaceWith(spot)
    body.append(guide)
    guide.hidden = false
    popup.setAttribute('aria-labelledby', guide.getAttribute('aria-labelledby'))
    if (!popup.open) popup.showModal()
    else popup.querySelector('button').focus()
    body.scrollTop = 0
    if (target && target !== guide) target.scrollIntoView()
  }
  methodGuides.forEach(guide => { guide.hidden = true })
  popup.addEventListener('close', () => {
    restore()
    if (returnTo) returnTo.focus({preventScroll:true})
  })
  function checkHash() {
    let id
    try { id = decodeURIComponent(location.hash.slice(1)) } catch { return }
    if (id === 'try-a-browser-first') {
      show(document.getElementById('setup-browser'))
      return
    }
    if (id === 'add-an-android-phone-tablet-or-tv' || id === 'android-setup-and-playback') {
      show(document.getElementById('connect-your-phone-and-tv'))
      return
    }
    const target = document.getElementById(id)
    const guide = target?.closest('.method-guide')
    if (guide) show(guide, null, target)
  }
  document.addEventListener('click', event => {
    const link = event.target.closest('a')
    if (!link || event.defaultPrevented || event.button !== 0 ||
        event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
    if (link.hash && link.pathname === location.pathname && link.origin === location.origin) {
      const target = document.getElementById(link.hash.slice(1))
      const guide = target?.closest('.method-guide')
      if (guide) {
        event.preventDefault()
        show(guide, popup.open ? null : link, target)
      } else if (popup.open && target) {
        popup.close()
      }
    }
  })
  window.addEventListener('hashchange', checkHash)
  checkHash()
}

// Resolve only official, non-expired packages from successful runs on main.
// Nothing contacts GitHub until someone deliberately clicks a download button.
let downloadLookup
function findDownloads() {
  if (downloadLookup) return downloadLookup
  const api = 'https://api.github.com/repos/JPLuker/Montessori/actions'
  const options = {credentials:'omit', signal:AbortSignal.timeout(4500)}
  const get = url => fetch(url, options).then(r => {
    if (!r.ok) throw new Error('Build unavailable')
    return r.json()
  })
  downloadLookup = get(api + '/workflows/ci.yml/runs?branch=main&event=push&status=success&per_page=3')
    .then(async data => {
      const packages = new Map()
      for (const run of data.workflow_runs || []) {
        if (!Number.isSafeInteger(run.id)) continue
        const {artifacts} = await get(api + '/runs/' + run.id + '/artifacts')
        for (const file of artifacts || []) {
          if (file.expired || !Number.isSafeInteger(file.id) || packages.has(file.name)) continue
          packages.set(file.name, {run:run.id, id:file.id})
        }
        if (['Montessori-Windows','Montessori-Mac-Apple','Montessori-Mac-Intel','Montessori-Android-debug']
              .every(name => packages.has(name))) break
      }
      return packages
    }).catch(() => {
      downloadLookup = null
      return new Map()
    })
  return downloadLookup
}
for (const link of document.querySelectorAll('a[data-package]')) {
  link.addEventListener('click', async event => {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey ||
        typeof AbortSignal.timeout !== 'function') return
    event.preventDefault()
    if (link.getAttribute('aria-busy') === 'true') return
    link.setAttribute('aria-busy', 'true')
    const label = link.textContent
    link.textContent = 'Finding the ' + link.dataset.platform + ' download…'
    try {
      const packages = await findDownloads()
      const found = packages.get(link.dataset.package) ||
        (link.dataset.package !== 'Montessori-Android-debug' && packages.get('Montessori-computer-app'))
      if (found) {
        location.assign('https://github.com/JPLuker/Montessori/actions/runs/' + found.run + '/artifacts/' + found.id)
      } else {
        location.assign(link.href)
      }
    } finally {
      link.removeAttribute('aria-busy')
      link.textContent = label
    }
  })
}
