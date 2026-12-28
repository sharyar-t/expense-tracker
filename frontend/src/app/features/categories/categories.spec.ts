import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Categories } from './categories';
import { Category } from './category.model';

const cafe: Category = { id: 1, name: 'Кафе' };
const gifts: Category = { id: 2, name: 'Подарки' };

describe('Categories', () => {
  let fixture: ComponentFixture<Categories>;
  let http: HttpTestingController;
  let page: HTMLElement;

  const nextRequest = (method: string, url = '/api/categories') =>
    vi.waitFor(() => http.expectOne({ method, url }));

  async function respondToList(categories: Category[]) {
    (await nextRequest('GET')).flush(categories);
    await fixture.whenStable();
  }

  function submitName(selector: string, name: string) {
    const input = page.querySelector<HTMLInputElement>(selector)!;
    input.value = name;
    input.dispatchEvent(new Event('input', { bubbles: true }));
    input.form!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  }

  const button = (label: string) =>
    [...page.querySelectorAll('button')].find((b) => b.getAttribute('aria-label') === label);

  const text = () => page.textContent!.replace(/\s+/g, ' ');

  beforeEach(async () => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(Categories);
    page = fixture.nativeElement;
    const expense = { amountMinor: 100, categoryId: 1, spentOn: '2026-12-28', note: '' };
    (await nextRequest('GET', '/api/expenses')).flush([
      { ...expense, id: 1 },
      { ...expense, id: 2 },
    ]);
    await respondToList([gifts, cafe]);
  });

  afterEach(() => {
    vi.restoreAllMocks();
    http.verify();
  });

  it('sorts categories and allows removing only unused ones', () => {
    expect([...page.querySelectorAll('li strong')].map((e) => e.textContent)).toEqual([
      'Кафе',
      'Подарки',
    ]);
    expect(text()).toContain('2 расхода');
    expect(button('Удалить: Кафе')).toBeUndefined();
    expect(button('Удалить: Подарки')).toBeDefined();
  });

  it('adds a category', async () => {
    submitName('#category-name-new', ' Спорт ');
    const request = await nextRequest('POST');
    expect(request.request.body).toEqual({ name: 'Спорт' });
    request.flush({ id: 3, name: 'Спорт' });
    await respondToList([cafe, gifts, { id: 3, name: 'Спорт' }]);

    expect(page.querySelectorAll('li').length).toBe(3);
    expect(page.querySelector<HTMLInputElement>('#category-name-new')!.value).toBe('');
  });

  it('does not send a blank name', async () => {
    submitName('#category-name-new', '  ');
    await fixture.whenStable();
    expect(text()).toContain('Введите название');
    http.expectNone({ method: 'POST' });
  });

  it('explains that the name is taken', async () => {
    submitName('#category-name-new', 'кафе');
    (await nextRequest('POST')).flush('', { status: 409, statusText: 'Conflict' });
    await vi.waitFor(() => expect(text()).toContain('Такая категория уже есть'));
  });

  it('renames a category', async () => {
    button('Переименовать: Кафе')!.click();
    await fixture.whenStable();
    expect(page.querySelector<HTMLInputElement>('#category-name-1')!.value).toBe('Кафе');

    submitName('#category-name-1', 'Рестораны');
    const request = await nextRequest('PUT', '/api/categories/1');
    expect(request.request.body).toEqual({ name: 'Рестораны' });
    request.flush({ id: 1, name: 'Рестораны' });
    await respondToList([{ id: 1, name: 'Рестораны' }, gifts]);

    expect(page.querySelector('#category-name-1')).toBeNull();
    expect(text()).toContain('Рестораны');
  });

  it('removes a category after confirmation', async () => {
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    button('Удалить: Подарки')!.click();
    (await nextRequest('DELETE', '/api/categories/2')).flush(null);
    await respondToList([cafe]);
    expect(page.querySelectorAll('li').length).toBe(1);
  });

  it('explains why a used category cannot be removed', async () => {
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    button('Удалить: Подарки')!.click();
    (await nextRequest('DELETE', '/api/categories/2')).flush('', {
      status: 409,
      statusText: 'Conflict',
    });
    (await nextRequest('GET', '/api/expenses')).flush([]);
    await respondToList([cafe, gifts]);
    expect(text()).toContain('относятся расходы');
  });
});
