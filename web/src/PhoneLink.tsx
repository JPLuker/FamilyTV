import {useEffect,useState} from 'react'
import {request} from './api'
import QrCode from './QrCode'
import FirewallNotice,{type Firewall} from './Firewall'

type Computer={phone_address:string;firewall?:Firewall}

// On the computer app, shows the address to open Montessori on a phone on the same Wi-Fi.
export default function PhoneLink(){
  const [address,setAddress]=useState('')
  const [firewall,setFirewall]=useState<Computer['firewall']>()
  useEffect(()=>{
    let active=true
    request<{computer?:Computer|null}>('admin').then(r=>{if(active){setAddress(r.computer?.phone_address||'');setFirewall(r.computer?.firewall)}}).catch(()=>{/* Shown elsewhere. */})
    return ()=>{active=false}
  },[])
  if(!address)return null
  return <aside className="phone-link" aria-labelledby="phone-link-title">
    <h2 id="phone-link-title">Use Montessori on your phone</h2>
    <div className="phone-link-body">
      <QrCode text={address} label={'QR code that opens '+address}/>
      <div>
        <p>Connect your phone to the same Wi-Fi as this computer, then point its camera at the code and tap the link. You can also type this address in the phone's browser:</p>
        <p className="phone-address"><a href={address}>{address.replace(/^http:\/\//,'')}</a></p>
      </div>
    </div>
    <FirewallNotice firewall={firewall}/>
    <p className="hint">Add it to your home screen or bookmarks so you can find it again. Montessori keeps running in the background, so this computer just needs to be on while your family watches.</p>
  </aside>
}
