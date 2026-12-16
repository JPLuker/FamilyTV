import {useEffect,useState} from 'react'
import {request} from './api'

type Computer={phone_address:string}

// On the computer app, shows the address to open FamilyTV on a phone on the same Wi-Fi.
export default function PhoneLink(){
  const [address,setAddress]=useState('')
  useEffect(()=>{
    let active=true
    request<{computer?:Computer|null}>('admin').then(r=>{if(active)setAddress(r.computer?.phone_address||'')}).catch(()=>{/* Shown elsewhere. */})
    return ()=>{active=false}
  },[])
  if(!address)return null
  return <aside className="phone-link" aria-labelledby="phone-link-title">
    <h2 id="phone-link-title">Use FamilyTV on your phone</h2>
    <p>On a phone connected to the same Wi-Fi as this computer, open the browser and type:</p>
    <p className="phone-address"><a href={address}>{address.replace(/^http:\/\//,'')}</a></p>
    <p className="hint">Add it to your home screen or bookmarks so you can find it again. This computer needs to stay on, with FamilyTV open, while your family watches.</p>
  </aside>
}
