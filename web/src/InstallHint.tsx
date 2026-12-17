import {useEffect,useState} from 'react'

type Prompt=Event&{prompt:()=>Promise<void>;userChoice:Promise<{outcome:string}>}

const installed=()=>matchMedia('(display-mode: fullscreen)').matches||matchMedia('(display-mode: standalone)').matches||(navigator as {standalone?:boolean}).standalone===true

// Shown on a linked screen before a session: how to keep Montessori on this
// screen as an app. Browsers only offer a real install over a secure address,
// so on the plain home-network address it explains the home-screen shortcut.
export default function InstallHint(){
  const [prompt,setPrompt]=useState<Prompt>()
  const [done,setDone]=useState(installed)
  useEffect(()=>{
    const offer=(e:Event)=>{e.preventDefault();setPrompt(e as Prompt)}
    const added=()=>{setDone(true);setPrompt(undefined)}
    addEventListener('beforeinstallprompt',offer)
    addEventListener('appinstalled',added)
    return ()=>{removeEventListener('beforeinstallprompt',offer);removeEventListener('appinstalled',added)}
  },[])
  if(done)return null
  const apple=/iPad|iPhone|iPod/.test(navigator.userAgent)||(navigator.userAgent.includes('Macintosh')&&navigator.maxTouchPoints>1)
  return <details className="install-hint">
    <summary>Keep Montessori on this screen</summary>
    {prompt?<>
      <p>Add Montessori as an app, so it opens full screen from its own icon.</p>
      <button type="button" onClick={async()=>{await prompt.prompt();const choice=await prompt.userChoice;if(choice.outcome==='accepted')setDone(true);setPrompt(undefined)}}>Add Montessori to this screen</button>
    </>:apple?<p>In Safari, tap the Share button, then <strong>Add to Home Screen</strong>. Montessori then opens from its own icon.</p>
    :<p>Open this browser’s menu and choose <strong>Add to Home screen</strong> or <strong>Install app</strong>. Montessori then opens from its own icon, and this screen stays linked.</p>}
  </details>
}
