import { HttpErrorResponse } from '@angular/common/http';
import {
  Component,
  afterNextRender,
  computed,
  inject,
  input,
  linkedSignal,
  output,
  signal,
} from '@angular/core';
import { FormField, form, maxLength, submit, validate } from '@angular/forms/signals';
import { CategoriesData } from '../categories-data';
import { Category } from '../category.model';

@Component({
  selector: 'app-category-form',
  imports: [FormField],
  templateUrl: './category-form.html',
  styleUrl: './category-form.scss',
})
export class CategoryForm {
  private readonly data = inject(CategoriesData);

  /** Категория, которую переименовывают. Без неё форма добавляет новую. */
  readonly category = input<Category>();
  /** Категория переименована. */
  readonly saved = output<void>();
  readonly cancelled = output<void>();

  protected readonly fieldId = computed(() => `category-name-${this.category()?.id ?? 'new'}`);
  protected readonly failure = signal('');
  protected readonly model = linkedSignal(() => ({ name: this.category()?.name ?? '' }));
  protected readonly categoryForm = form(this.model, (path) => {
    validate(path.name, ({ value }) =>
      value().trim() ? undefined : { kind: 'name', message: 'Введите название' },
    );
    maxLength(path.name, 50, { message: 'Не больше 50 символов' });
  });

  constructor() {
    afterNextRender(() => {
      if (this.category()) {
        this.categoryForm.name().focusBoundControl();
      }
    });
  }

  protected async save(event: Event): Promise<void> {
    event.preventDefault();
    this.failure.set('');

    if (this.categoryForm().invalid()) {
      this.categoryForm().markAsTouched();
      this.categoryForm.name().focusBoundControl();
      return;
    }

    await submit(this.categoryForm, async () => {
      const category = this.category();
      const name = this.model().name.trim();
      try {
        await (category ? this.data.rename(category.id, name) : this.data.add(name));
      } catch (error) {
        const exists = error instanceof HttpErrorResponse && error.status === 409;
        this.failure.set(
          exists
            ? 'Такая категория уже есть.'
            : 'Не удалось сохранить категорию. Попробуйте ещё раз.',
        );
        return;
      }
      if (category) {
        this.saved.emit();
        return;
      }
      this.categoryForm().reset({ name: '' });
      this.categoryForm.name().focusBoundControl();
    });
  }
}
