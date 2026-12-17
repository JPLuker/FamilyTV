// A labeled empty spot for Joseph's own art. Montessori ships no AI-made pictures or characters,
// so every illustration is a placeholder until real art arrives. docs/ART-NEEDED.md lists each spot.
export default function ArtPlaceholder({spot,label,state,className=''}:{spot:string;label:string;state?:string;className?:string}){
  return <span className={'art-slot '+className} data-art={spot} data-state={state} aria-hidden="true">
    <b>{label}</b><small>Art needed{state?' · '+state:''}</small>
  </span>
}
