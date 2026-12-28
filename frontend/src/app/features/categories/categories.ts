import { HttpErrorResponse } from '@angular/common/http';
import { Component, Injector, afterNextRender, computed, inject, signal } from '@angular/core';
import { ExpensesData } from '../expenses/expenses-data';
import { CategoriesData } from './categories-data';
import { Category } from './category.model';
import { CategoryForm } from './components/category-form';

const pluralRules = new Intl.PluralRules('ru-RU');
const expenseWords: Partial<Record<Intl.LDMLPluralRule, string>> = {
  one: 'расход',
  few: 'расхода',
};

function formatUsage(count: number): string {
  return count
    ? `${count} ${expenseWords[pluralRules.select(count)] ?? 'расходов'}`
    : 'Нет расходов';
}

@Component({
  selector: 'app-categories',
  imports: [CategoryForm],
  templateUrl: './categories.html',
  styleUrl: './categories.scss',
})
export class Categories {
  private readonly data = inject(CategoriesData);
  private readonly expenses = inject(ExpensesData).expenses;
  private readonly injector = inject(Injector);

  protected readonly resource = this.data.categories;
  protected readonly editingId = signal<number | undefined>(undefined);
  protected readonly failure = signal('');

  protected readonly rows = computed(() => {
    // Если расходы не загрузились, счётчики не показываем, а удаление проверит сервер.
    const expenses = this.expenses.hasValue() ? this.expenses.value() : undefined;
    const counts = new Map<number, number>();
    for (const { categoryId } of expenses ?? []) {
      counts.set(categoryId, (counts.get(categoryId) ?? 0) + 1);
    }
    return this.data.sorted().map((category) => {
      const count = expenses && (counts.get(category.id) ?? 0);
      return {
        category,
        usage: count === undefined ? '' : formatUsage(count),
        removable: !count,
      };
    });
  });

  protected stopEditing(id: number): void {
    this.editingId.set(undefined);
    afterNextRender(() => document.getElementById(`rename-category-${id}`)?.focus(), {
      injector: this.injector,
    });
  }

  protected async remove(category: Category): Promise<void> {
    if (!confirm(`Удалить категорию «${category.name}»?`)) {
      return;
    }
    this.failure.set('');
    try {
      await this.data.remove(category.id);
    } catch (error) {
      const used = error instanceof HttpErrorResponse && error.status === 409;
      this.failure.set(
        used
          ? `К категории «${category.name}» относятся расходы, поэтому удалить её нельзя.`
          : 'Не удалось удалить категорию. Попробуйте ещё раз.',
      );
      this.resource.reload();
      this.expenses.reload();
    }
  }
}
