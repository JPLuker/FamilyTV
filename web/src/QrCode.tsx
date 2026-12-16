import qrcode from 'qrcode-generator'
import {useMemo} from 'react'

// A QR code drawn as SVG, dark on white in every theme so phone cameras can read it.
export default function QrCode({text,label,size=176}:{text:string;label:string;size?:number}){
  const {path,count}=useMemo(()=>{
    const qr=qrcode(0,'M');qr.addData(text);qr.make()
    const count=qr.getModuleCount();let path=''
    for(let row=0;row<count;row++)for(let col=0;col<count;col++)if(qr.isDark(row,col))path+=`M${col+4} ${row+4}h1v1h-1z`
    return {path,count}
  },[text])
  const side=count+8
  return <svg className="qr-code" role="img" aria-label={label} width={size} height={size} viewBox={`0 0 ${side} ${side}`} shapeRendering="crispEdges">
    <rect width={side} height={side} fill="#fff"/><path d={path} fill="#000"/>
  </svg>
}
