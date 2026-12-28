import { Component, inject, input, signal } from '@angular/core';
import { FormField, form, maxLength, required, submit, validate } from '@angular/forms/signals';
import { parseAmount, toDateInput } from '../expense-format';
import { ExpensesData } from '../expenses-data';

function emptyExpense() {
  return { amount: '', category: '', spentOn: toDateInput(new Date()), note: '' };
}

@Component({
  selector: 'app-expense-form',
  imports: [FormField],
  templateUrl: './expense-form.html',
  styleUrl: './expense-form.scss',
})
export class ExpenseForm {
  private readonly data = inject(ExpensesData);

  /** Подсказки для поля категории. */
  readonly categories = input<string[]>([]);

  protected readonly failed = signal(false);
  protected readonly model = signal(emptyExpense());
  protected readonly expenseForm = form(this.model, (path) => {
    validate(path.amount, ({ value }) =>
      parseAmount(value()) === undefined
        ? { kind: 'amount', message: 'Введите сумму больше нуля, например 1250,50' }
        : undefined,
    );
    validate(path.category, ({ value }) =>
      value().trim() ? undefined : { kind: 'category', message: 'Укажите категорию' },
    );
    maxLength(path.category, 50, { message: 'Не больше 50 символов' });
    required(path.spentOn, { message: 'Укажите дату' });
    maxLength(path.note, 500, { message: 'Не больше 500 символов' });
  });

  protected async save(event: Event): Promise<void> {
    event.preventDefault();
    this.failed.set(false);

    if (this.expenseForm().invalid()) {
      this.expenseForm().markAsTouched();
      this.expenseForm().errorSummary()[0]?.fieldTree().focusBoundControl();
      return;
    }

    await submit(this.expenseForm, async () => {
      const { amount, category, spentOn, note } = this.model();
      const amountMinor = parseAmount(amount);
      if (amountMinor === undefined) {
        return;
      }
      try {
        await this.data.add({ amountMinor, category: category.trim(), spentOn, note: note.trim() });
      } catch {
        this.failed.set(true);
        return;
      }
      // Дату оставляем: так удобнее вносить несколько расходов за один день.
      this.expenseForm().reset({ ...emptyExpense(), spentOn });
      this.expenseForm.amount().focusBoundControl();
    });
  }
}
