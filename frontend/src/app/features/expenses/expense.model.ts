export interface ExpenseDraft {
  /** Сумма в сотых долях валюты: 12,50 → 1250. */
  amountMinor: number;
  category: string;
  /** Календарная дата в формате YYYY-MM-DD. */
  spentOn: string;
  note: string;
}

export interface Expense extends ExpenseDraft {
  id: number;
}
