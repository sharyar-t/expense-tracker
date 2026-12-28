import { HttpClient, httpResource } from '@angular/common/http';
import { Service, computed, inject } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { Category } from './category.model';

const CATEGORIES_URL = '/api/categories';

@Service()
export class CategoriesData {
  private readonly http = inject(HttpClient);

  readonly categories = httpResource<Category[]>(() => CATEGORIES_URL);

  /** Категории по алфавиту. Пока они не загружены, список пуст. */
  readonly sorted = computed(() =>
    this.categories.hasValue()
      ? [...this.categories.value()].sort((a, b) => a.name.localeCompare(b.name, 'ru'))
      : [],
  );

  async add(name: string): Promise<void> {
    await firstValueFrom(this.http.post<Category>(CATEGORIES_URL, { name }));
    this.categories.reload();
  }

  async rename(id: number, name: string): Promise<void> {
    await firstValueFrom(this.http.put<Category>(`${CATEGORIES_URL}/${id}`, { name }));
    this.categories.reload();
  }

  async remove(id: number): Promise<void> {
    await firstValueFrom(this.http.delete<void>(`${CATEGORIES_URL}/${id}`));
    this.categories.reload();
  }
}
