import { Component, computed, input, output } from '@angular/core';
import { Expense } from '../expense.model';
import { formatAmount, formatDate } from '../expense-format';

@Component({
  selector: 'app-expense-list',
  templateUrl: './expense-list.html',
  styleUrl: './expense-list.scss',
})
export class ExpenseList {
  readonly expenses = input.required<Expense[]>();
  readonly removed = output<Expense>();

  protected readonly rows = computed(() =>
    this.expenses().map((expense) => {
      const amount = formatAmount(expense.amountMinor);
      const date = formatDate(expense.spentOn);
      return {
        expense,
        amount,
        date,
        removeLabel: `Удалить: ${expense.category}, ${amount}, ${date}`,
      };
    }),
  );
}
