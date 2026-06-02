export interface IconProps {
  name: string
  size?: number
  color?: string
  className?: string
}

export function Icon({ name, size = 20, color, className }: IconProps) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke={color || 'currentColor'}
      strokeWidth={1.9}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
      data-icon={name}
    />
  )
}
