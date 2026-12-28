import {
  Component,
  afterRenderEffect,
  inject,
  input,
  linkedSignal,
  output,
  untracked,
} from '@angular/core';
import { FormField, form, maxLength, required, submit, validate } from '@angular/forms/signals';
import { Category } from '../../categories/category.model';
import { Expense } from '../expense.model';
import { formatAmount, parseAmount, toDateInput } from '../expense-format';
import { ExpensesData } from '../expenses-data';

function emptyExpense() {
  return { amount: '', categoryId: '', spentOn: toDateInput(new Date()), note: '' };
}

function fromExpense({ amountMinor, categoryId, spentOn, note }: Expense) {
  return { amount: formatAmount(amountMinor), categoryId: String(categoryId), spentOn, note };
}

@Component({
  selector: 'app-expense-form',
  imports: [FormField],
  templateUrl: './expense-form.html',
  styleUrl: './expense-form.scss',
})
export class ExpenseForm {
  private readonly data = inject(ExpensesData);

  /** Категории, из которых можно выбрать. */
  readonly categories = input<Category[]>([]);

  /** Расход, который редактируется. Без него форма добавляет новый. */
  readonly expense = input<Expense>();
  /** Расход изменён и сохранён. */
  readonly saved = output<Expense>();
  readonly cancelled = output<void>();

  protected readonly failed = linkedSignal({ source: this.expense, computation: () => false });
  protected readonly model = linkedSignal(() => {
    const expense = this.expense();
    return expense ? fromExpense(expense) : emptyExpense();
  });
  protected readonly expenseForm = form(this.model, (path) => {
    validate(path.amount, ({ value }) =>
      parseAmount(value()) === undefined
        ? { kind: 'amount', message: 'Введите сумму больше нуля, например 1250,50' }
        : undefined,
    );
    required(path.categoryId, { message: 'Укажите категорию' });
    required(path.spentOn, { message: 'Укажите дату' });
    maxLength(path.note, 500, { message: 'Не больше 500 символов' });
  });

  constructor() {
    afterRenderEffect(() => {
      if (this.expense()) {
        untracked(() => this.expenseForm.amount().focusBoundControl());
      }
    });
  }

  protected async save(event: Event): Promise<void> {
    event.preventDefault();
    this.failed.set(false);

    if (this.expenseForm().invalid()) {
      this.expenseForm().markAsTouched();
      this.expenseForm().errorSummary()[0]?.fieldTree().focusBoundControl();
      return;
    }

    await submit(this.expenseForm, async () => {
      const expense = this.expense();
      const { amount, categoryId, spentOn, note } = this.model();
      const amountMinor = parseAmount(amount);
      if (amountMinor === undefined) {
        return;
      }
      const draft = { amountMinor, categoryId: Number(categoryId), spentOn, note: note.trim() };
      try {
        await (expense ? this.data.update(expense.id, draft) : this.data.add(draft));
      } catch {
        // Пока шёл запрос, могли открыть другой расход: ошибка относится не к нему.
        if (this.expense() === expense) {
          this.failed.set(true);
        }
        return;
      }
      if (expense) {
        this.saved.emit(expense);
        return;
      }
      // Дату оставляем: так удобнее вносить несколько расходов за один день.
      this.expenseForm().reset({ ...emptyExpense(), spentOn });
      this.expenseForm.amount().focusBoundControl();
    });
  }
}
