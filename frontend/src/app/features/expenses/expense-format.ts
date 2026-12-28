const amountFormat = new Intl.NumberFormat('ru-RU', {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

const dateFormat = new Intl.DateTimeFormat('ru-RU', {
  day: 'numeric',
  month: 'long',
  year: 'numeric',
  timeZone: 'UTC',
});

/** Переводит ввод вроде «1 250,5» в сотые доли. Возвращает undefined, если это не сумма больше нуля. */
export function parseAmount(input: string): number | undefined {
  const match = /^(\d{1,10})(?:[.,](\d{1,2}))?$/.exec(input.replace(/\s/g, ''));
  if (!match) {
    return undefined;
  }
  const minor = Number(match[1]) * 100 + Number((match[2] ?? '').padEnd(2, '0'));
  return minor > 0 ? minor : undefined;
}

export function formatAmount(minor: number): string {
  return amountFormat.format(minor / 100);
}

/** Форматирует календарную дату YYYY-MM-DD без сдвига из-за часового пояса. */
export function formatDate(date: string): string {
  return dateFormat.format(new Date(`${date}T00:00:00Z`));
}

/** Возвращает дату по местному времени в формате YYYY-MM-DD. */
export function toDateInput(date: Date): string {
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${date.getFullYear()}-${month}-${day}`;
}
