import {useState} from 'react'

export type Firewall={name?:string;opened?:boolean;command?:string}

// A firewall on this computer can stop the TV or a phone reaching Montessori.
// Montessori can't change it itself, so it says plainly what to run.
export default function FirewallNotice({firewall}:{firewall?:Firewall}){
  const [copied,setCopied]=useState(false)
  if(!firewall?.name||firewall.opened||!firewall.command)return null
  return <div className="notice warn firewall-notice">
    <p><strong>This computer’s firewall may stop other screens reaching Montessori.</strong> If a TV or phone just keeps loading, open a terminal on this computer and run this, then type your computer password:</p>
    <pre><code>{firewall.command}</code></pre>
    <button type="button" onClick={()=>{void navigator.clipboard?.writeText(firewall.command!).then(()=>setCopied(true),()=>{/* Select it by hand. */})}}>{copied?'Copied':'Copy command'}</button>
    <p className="hint">It lets in only devices on your home or school network, only for Montessori.</p>
  </div>
}
