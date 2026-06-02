export interface LogoProps {
  size?: number
  showMark?: boolean
}

export function LogoMark({ size = 32 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 32 32"
      fill="none"
      className="cr-logo-mark"
    >
      <rect x={1} y={1} width={30} height={30} rx={8} fill="#0C0F16" stroke="#1E2438" />
    </svg>
  )
}

export function Logo({ size = 32 }: LogoProps) {
  return (
    <div className="cr-logo">
      <LogoMark size={size} />
      <span className="cr-logo-word">Crucible</span>
    </div>
  )
}
