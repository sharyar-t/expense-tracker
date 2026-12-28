import { formatAmount, formatDate, parseAmount, toDateInput } from './expense-format';

describe('expense-format', () => {
  it.each([
    ['12', 1200],
    ['12,5', 1250],
    ['12.05', 1205],
    ['1 250,99', 125099],
    ['0,01', 1],
  ])('parses "%s"', (input, expected) => {
    expect(parseAmount(input)).toBe(expected);
  });

  it.each(['', '0', '0,00', '-5', '1,234', 'abc', '1e5', '12345678901'])(
    'rejects "%s"',
    (input) => {
      expect(parseAmount(input)).toBeUndefined();
    },
  );

  it('formats amounts and dates', () => {
    expect(formatAmount(125050).replace(/\s/g, ' ')).toBe('1 250,50');
    expect(formatDate('2026-12-28')).toContain('28 декабря 2026');
  });

  it('uses the local calendar date', () => {
    expect(toDateInput(new Date(2026, 0, 5, 0, 30))).toBe('2026-01-05');
  });
});
