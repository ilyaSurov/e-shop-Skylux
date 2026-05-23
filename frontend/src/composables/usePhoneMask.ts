export function formatPhone(value: string): string {
  const digits = value.replace(/\D/g, '').slice(0, 11)
  if (!digits) return ''
  let d = digits
  if (d[0] === '8') d = '7' + d.slice(1)
  if (d[0] !== '7' && d.length) d = '7' + d
  const parts = ['+7']
  if (d.length > 1) parts.push(' (' + d.slice(1, 4))
  if (d.length >= 4) parts[parts.length - 1] += ')'
  if (d.length > 4) parts.push(' ' + d.slice(4, 7))
  if (d.length > 7) parts.push('-' + d.slice(7, 9))
  if (d.length > 9) parts.push('-' + d.slice(9, 11))
  return parts.join('')
}

export function isValidPhone(value: string): boolean {
  const digits = value.replace(/\D/g, '')
  return digits.length === 11 && (digits[0] === '7' || digits[0] === '8')
}
