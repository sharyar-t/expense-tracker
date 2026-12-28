import { Component, Injector, afterNextRender, computed, inject, signal } from '@angular/core';
import { CategoriesData } from '../categories/categories-data';
import { ExpenseForm } from './components/expense-form';
import { ExpenseList, editButtonId } from './components/expense-list';
import { Expense, NamedExpense } from './expense.model';
import { formatAmount } from './expense-format';
import { ExpensesData } from './expenses-data';

@Component({
  selector: 'app-expenses',
  imports: [ExpenseForm, ExpenseList],
  templateUrl: './expenses.html',
  styleUrl: './expenses.scss',
})
export class Expenses {
  private readonly data = inject(ExpensesData);
  private readonly categoriesData = inject(CategoriesData);
  private readonly injector = inject(Injector);

  protected readonly removeFailed = signal(false);
  protected readonly editing = signal<Expense | undefined>(undefined);

  protected readonly categories = this.categoriesData.sorted;
  // Список показываем, только когда известны и расходы, и названия категорий.
  protected readonly ready = computed(
    () => this.data.expenses.hasValue() && this.categoriesData.categories.hasValue(),
  );
  protected readonly failed = computed(
    () => !!this.data.expenses.error() || !!this.categoriesData.categories.error(),
  );

  protected readonly expenses = computed<NamedExpense[]>(() => {
    if (!this.data.expenses.hasValue()) {
      return [];
    }
    const names = new Map(this.categories().map(({ id, name }) => [id, name]));
    return this.data.expenses.value().map((expense) => ({
      ...expense,
      category: names.get(expense.categoryId) ?? 'Неизвестная категория',
    }));
  });
  protected readonly total = computed(() =>
    formatAmount(this.expenses().reduce((sum, expense) => sum + expense.amountMinor, 0)),
  );

  protected retry(): void {
    for (const resource of [this.data.expenses, this.categoriesData.categories]) {
      if (resource.error()) {
        resource.reload();
      }
    }
  }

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

  protected async remove(expense: NamedExpense): Promise<void> {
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
      this.data.expenses.reload();
    }
  }
}
