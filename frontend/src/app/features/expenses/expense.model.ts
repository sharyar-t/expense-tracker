export interface ExpenseDraft {
  /** Сумма в сотых долях валюты: 12,50 → 1250. */
  amountMinor: number;
  categoryId: number;
  /** Календарная дата в формате YYYY-MM-DD. */
  spentOn: string;
  note: string;
}

export interface Expense extends ExpenseDraft {
  id: number;
}

/** Расход вместе с названием категории для показа в списке. */
export interface NamedExpense extends Expense {
  category: string;
}
