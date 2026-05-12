export function formatCurrency(amount: number) {
  const formatter = new Intl.NumberFormat('en-US', {
    maximumFractionDigits: 0,
  })

  const absoluteValue = formatter.format(Math.abs(amount))
  return `${amount < 0 ? '-' : ''}BDT ${absoluteValue}`
}

export function formatMoney(amount: number) {
  return formatCurrency(amount)
}
