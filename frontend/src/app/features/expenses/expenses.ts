import { Component, computed, inject, signal } from '@angular/core';
import { ExpenseForm } from './components/expense-form';
import { ExpenseList } from './components/expense-list';
import { Expense } from './expense.model';
import { formatAmount } from './expense-format';
import { ExpensesData } from './expenses-data';

const DEFAULT_CATEGORIES = ['Продукты', 'Кафе', 'Транспорт', 'Жильё', 'Здоровье', 'Развлечения'];

@Component({
  selector: 'app-expenses',
  imports: [ExpenseForm, ExpenseList],
  templateUrl: './expenses.html',
  styleUrl: './expenses.scss',
})
export class Expenses {
  private readonly data = inject(ExpensesData);

  protected readonly resource = this.data.expenses;
  protected readonly removeFailed = signal(false);

  protected readonly expenses = computed(() =>
    this.resource.hasValue() ? this.resource.value() : [],
  );
  protected readonly total = computed(() =>
    formatAmount(this.expenses().reduce((sum, expense) => sum + expense.amountMinor, 0)),
  );
  protected readonly categories = computed(() => [
    ...new Set([...DEFAULT_CATEGORIES, ...this.expenses().map((expense) => expense.category)]),
  ]);

  protected async remove(expense: Expense): Promise<void> {
    const amount = formatAmount(expense.amountMinor);
    if (!confirm(`Удалить расход «${expense.category}» на сумму ${amount}?`)) {
      return;
    }
    this.removeFailed.set(false);
    try {
      await this.data.remove(expense.id);
    } catch {
      this.removeFailed.set(true);
      this.resource.reload();
    }
  }
}
