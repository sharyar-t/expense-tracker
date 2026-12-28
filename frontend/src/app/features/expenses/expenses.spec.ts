import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Expense } from './expense.model';
import { Expenses } from './expenses';

const lunch: Expense = {
  id: 1,
  amountMinor: 125050,
  categoryId: 1,
  spentOn: '2026-12-28',
  note: 'обед',
};

describe('Expenses', () => {
  let fixture: ComponentFixture<Expenses>;
  let http: HttpTestingController;
  let page: HTMLElement;

  // Запросы уходят только после обработки сигналов, поэтому ждём их появления.
  const nextRequest = (method: string, url = '/api/expenses') =>
    vi.waitFor(() => http.expectOne({ method, url }));

  async function respondToList(expenses: Expense[]) {
    (await nextRequest('GET')).flush(expenses);
    await fixture.whenStable();
  }

  function type(selector: string, value: string) {
    const input = page.querySelector<HTMLInputElement>(selector)!;
    input.value = value;
    input.dispatchEvent(new Event('input', { bubbles: true }));
  }

  function submitForm() {
    page
      .querySelector('form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  }

  const button = (label: string) =>
    [...page.querySelectorAll('button')].find((b) => b.textContent!.trim() === label)!;

  const value = (selector: string) => page.querySelector<HTMLInputElement>(selector)!.value;

  const text = () => page.textContent!.replace(/\s+/g, ' ');

  beforeEach(async () => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(Expenses);
    page = fixture.nativeElement;
    (await nextRequest('GET', '/api/categories')).flush([
      { id: 1, name: 'Кафе' },
      { id: 2, name: 'Транспорт' },
    ]);
  });

  afterEach(() => {
    vi.restoreAllMocks();
    http.verify();
  });

  it('shows expenses and the total', async () => {
    await respondToList([lunch, { ...lunch, id: 2, amountMinor: 50 }]);

    expect(page.querySelectorAll('li').length).toBe(2);
    expect(text()).toContain('Всего: 1 251,00');
    expect(page.querySelector('li strong')!.textContent).toBe('Кафе');
    expect(text()).toContain('28 декабря 2026');
  });

  it('shows an error and retries', async () => {
    (await nextRequest('GET')).flush('', { status: 500, statusText: 'Internal Server Error' });
    await fixture.whenStable();
    expect(text()).toContain('Не удалось загрузить расходы');

    const retry = [...page.querySelectorAll('button')].find((b) => b.textContent === 'Повторить');
    retry!.click();
    await respondToList([]);
    expect(text()).toContain('Расходов пока нет');
  });

  it('does not send an invalid expense', async () => {
    await respondToList([]);

    submitForm();
    await fixture.whenStable();

    expect(text()).toContain('Введите сумму больше нуля');
    expect(text()).toContain('Укажите категорию');
    http.expectNone({ method: 'POST' });
  });

  it('adds an expense, clears the form and reloads the list', async () => {
    await respondToList([]);

    type('#amount', '1 250,50');
    type('#category', '1');
    type('#spent-on', '2026-12-28');
    type('#note', 'обед');
    submitForm();

    const request = await nextRequest('POST');
    expect(request.request.body).toEqual({
      amountMinor: 125050,
      categoryId: 1,
      spentOn: '2026-12-28',
      note: 'обед',
    });
    request.flush(lunch);
    await respondToList([lunch]);

    expect(page.querySelectorAll('li').length).toBe(1);
    expect(page.querySelector<HTMLInputElement>('#amount')!.value).toBe('');
    expect(page.querySelector<HTMLInputElement>('#spent-on')!.value).toBe('2026-12-28');
    expect(text()).not.toContain('Введите сумму');
  });

  it('keeps the input when saving fails', async () => {
    await respondToList([]);

    type('#amount', '10');
    type('#category', '1');
    submitForm();
    (await nextRequest('POST')).flush('', { status: 500, statusText: 'Internal Server Error' });

    await vi.waitFor(() => expect(text()).toContain('Не удалось сохранить расход'));
    expect(page.querySelector<HTMLInputElement>('#amount')!.value).toBe('10');
  });

  it('removes an expense only after confirmation', async () => {
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false);
    await respondToList([lunch]);
    const remove = button('Удалить');

    remove.click();
    await fixture.whenStable();
    http.expectNone({ method: 'DELETE' });

    confirm.mockReturnValue(true);
    remove.click();
    (await nextRequest('DELETE', '/api/expenses/1')).flush(null);
    await respondToList([]);

    expect(page.querySelectorAll('li').length).toBe(0);
  });

  it('edits an expense in the form', async () => {
    await respondToList([lunch]);

    button('Изменить').click();
    await fixture.whenStable();
    expect(text()).toContain('Изменить расход');
    expect(value('#amount').replace(/\s/g, ' ')).toBe('1 250,50');
    expect(value('#category')).toBe('1');
    expect(value('#spent-on')).toBe('2026-12-28');
    expect(value('#note')).toBe('обед');

    type('#amount', '99,90');
    submitForm();
    const request = await nextRequest('PUT', '/api/expenses/1');
    expect(request.request.body).toEqual({
      amountMinor: 9990,
      categoryId: 1,
      spentOn: '2026-12-28',
      note: 'обед',
    });
    request.flush({ ...lunch, amountMinor: 9990 });
    await respondToList([{ ...lunch, amountMinor: 9990 }]);

    expect(text()).toContain('Новый расход');
    expect(text()).toContain('Всего: 99,90');
    expect(value('#amount')).toBe('');
  });

  it('switches between expenses and cancels without saving', async () => {
    await respondToList([lunch, { ...lunch, id: 2, categoryId: 2 }]);

    button('Изменить').click();
    await fixture.whenStable();
    type('#note', 'другое');
    await fixture.whenStable();
    page.querySelector<HTMLButtonElement>('#edit-expense-2')!.click();
    await fixture.whenStable();
    expect(value('#category')).toBe('2');
    expect(value('#note')).toBe('обед');

    button('Отмена').click();
    await fixture.whenStable();
    expect(text()).toContain('Новый расход');
    http.expectNone({ method: 'PUT' });
  });

  it('keeps the edited values when saving fails', async () => {
    await respondToList([lunch]);

    button('Изменить').click();
    await fixture.whenStable();
    type('#amount', '10');
    submitForm();
    (await nextRequest('PUT', '/api/expenses/1')).flush('', {
      status: 500,
      statusText: 'Internal Server Error',
    });

    await vi.waitFor(() => expect(text()).toContain('Не удалось сохранить расход'));
    expect(text()).toContain('Изменить расход');
    expect(value('#amount')).toBe('10');
  });

  it('closes the form when the edited expense is removed', async () => {
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    await respondToList([lunch]);

    button('Изменить').click();
    await fixture.whenStable();
    button('Удалить').click();
    (await nextRequest('DELETE', '/api/expenses/1')).flush(null);
    await respondToList([]);

    expect(text()).toContain('Новый расход');
  });
});
