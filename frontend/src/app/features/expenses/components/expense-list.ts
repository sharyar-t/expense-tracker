import { Component, computed, input, output } from '@angular/core';
import { NamedExpense } from '../expense.model';
import { formatAmount, formatDate } from '../expense-format';

/** ID кнопки «Изменить»: по нему страница возвращает фокус после редактирования. */
export function editButtonId(expenseId: number): string {
  return `edit-expense-${expenseId}`;
}

@Component({
  selector: 'app-expense-list',
  templateUrl: './expense-list.html',
  styleUrl: './expense-list.scss',
})
export class ExpenseList {
  readonly expenses = input.required<NamedExpense[]>();
  readonly edited = output<NamedExpense>();
  readonly removed = output<NamedExpense>();

  protected readonly rows = computed(() =>
    this.expenses().map((expense) => {
      const amount = formatAmount(expense.amountMinor);
      const date = formatDate(expense.spentOn);
      const summary = `${expense.category}, ${amount}, ${date}`;
      return {
        expense,
        amount,
        date,
        editId: editButtonId(expense.id),
        editLabel: `Изменить: ${summary}`,
        removeLabel: `Удалить: ${summary}`,
      };
    }),
  );
}
