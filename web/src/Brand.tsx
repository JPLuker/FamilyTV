import ArtPlaceholder from './ArtPlaceholder'

export default function Brand() {
  return <strong className="brand">Montessori</strong>
}

// Decorative only: a labeled spot for the welcome picture until Joseph's art is in.
export function ToyTV() {
  return <ArtPlaceholder spot="welcome-picture" label="Art" className="toy-tv"/>
}
