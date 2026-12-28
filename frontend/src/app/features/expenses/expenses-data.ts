import { HttpClient, httpResource } from '@angular/common/http';
import { Service, inject } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { Expense, ExpenseDraft } from './expense.model';

const EXPENSES_URL = '/api/expenses';

@Service()
export class ExpensesData {
  private readonly http = inject(HttpClient);

  readonly expenses = httpResource<Expense[]>(() => EXPENSES_URL);

  async add(draft: ExpenseDraft): Promise<void> {
    await firstValueFrom(this.http.post<Expense>(EXPENSES_URL, draft));
    this.expenses.reload();
  }

  async update(id: number, draft: ExpenseDraft): Promise<void> {
    await firstValueFrom(this.http.put<Expense>(`${EXPENSES_URL}/${id}`, draft));
    this.expenses.reload();
  }

  async remove(id: number): Promise<void> {
    await firstValueFrom(this.http.delete<void>(`${EXPENSES_URL}/${id}`));
    this.expenses.reload();
  }
}
