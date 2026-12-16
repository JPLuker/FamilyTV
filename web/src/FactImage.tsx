import {useState} from 'react'

// A parent-added picture with its credit. It disappears quietly if it can't load.
export default function FactImage({picture}:{picture?:{src:string;alt:string;credit:string}}){
  const [broken,setBroken]=useState('')
  if(!picture||broken===picture.src)return null
  return <span className="fact-image"><img src={picture.src} alt={picture.alt} onError={()=>setBroken(picture.src)}/><small>{picture.credit}</small></span>
}
