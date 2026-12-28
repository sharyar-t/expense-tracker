import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Expense } from './expense.model';
import { Expenses } from './expenses';

const lunch: Expense = {
  id: 1,
  amountMinor: 125050,
  category: 'Кафе',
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

  const text = () => page.textContent!.replace(/\s+/g, ' ');

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(Expenses);
    page = fixture.nativeElement;
  });

  afterEach(() => {
    vi.restoreAllMocks();
    http.verify();
  });

  it('shows expenses and the total', async () => {
    await respondToList([lunch, { ...lunch, id: 2, amountMinor: 50 }]);

    expect(page.querySelectorAll('li').length).toBe(2);
    expect(text()).toContain('Всего: 1 251,00');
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
    type('#category', ' Кафе ');
    type('#spent-on', '2026-12-28');
    type('#note', 'обед');
    submitForm();

    const request = await nextRequest('POST');
    expect(request.request.body).toEqual({
      amountMinor: 125050,
      category: 'Кафе',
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
    type('#category', 'Кафе');
    submitForm();
    (await nextRequest('POST')).flush('', { status: 500, statusText: 'Internal Server Error' });

    await vi.waitFor(() => expect(text()).toContain('Не удалось сохранить расход'));
    expect(page.querySelector<HTMLInputElement>('#amount')!.value).toBe('10');
  });

  it('removes an expense only after confirmation', async () => {
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(false);
    await respondToList([lunch]);
    const remove = page.querySelector<HTMLButtonElement>('li button')!;

    remove.click();
    await fixture.whenStable();
    http.expectNone({ method: 'DELETE' });

    confirm.mockReturnValue(true);
    remove.click();
    (await nextRequest('DELETE', '/api/expenses/1')).flush(null);
    await respondToList([]);

    expect(page.querySelectorAll('li').length).toBe(0);
  });
});
