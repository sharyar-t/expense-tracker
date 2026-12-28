import { Component, Injector, afterNextRender, computed, inject, signal } from '@angular/core';
import { ExpenseForm } from './components/expense-form';
import { ExpenseList, editButtonId } from './components/expense-list';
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
  private readonly injector = inject(Injector);

  protected readonly resource = this.data.expenses;
  protected readonly removeFailed = signal(false);
  protected readonly editing = signal<Expense | undefined>(undefined);

  protected readonly expenses = computed(() =>
    this.resource.hasValue() ? this.resource.value() : [],
  );
  protected readonly total = computed(() =>
    formatAmount(this.expenses().reduce((sum, expense) => sum + expense.amountMinor, 0)),
  );
  protected readonly categories = computed(() => [
    ...new Set([...DEFAULT_CATEGORIES, ...this.expenses().map((expense) => expense.category)]),
  ]);

  protected stopEditing(expense: Expense): void {
    // Пока сохранялся этот расход, могли открыть другой: его форму не закрываем.
    if (this.editing() !== expense) {
      return;
    }
    this.editing.set(undefined);
    afterNextRender(() => document.getElementById(editButtonId(expense.id))?.focus(), {
      injector: this.injector,
    });
  }

  protected async remove(expense: Expense): Promise<void> {
    const amount = formatAmount(expense.amountMinor);
    if (!confirm(`Удалить расход «${expense.category}» на сумму ${amount}?`)) {
      return;
    }
    this.removeFailed.set(false);
    try {
      await this.data.remove(expense.id);
      if (this.editing()?.id === expense.id) {
        this.editing.set(undefined);
      }
    } catch {
      this.removeFailed.set(true);
      this.resource.reload();
    }
  }
}
