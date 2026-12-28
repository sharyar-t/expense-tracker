import { Routes } from '@angular/router';

export const routes: Routes = [
  {
    path: '',
    title: 'Расходы',
    loadComponent: () => import('./features/expenses/expenses').then((m) => m.Expenses),
  },
  {
    path: 'categories',
    title: 'Категории',
    loadComponent: () => import('./features/categories/categories').then((m) => m.Categories),
  },
  { path: '**', redirectTo: '' },
];
