import { Routes } from '@angular/router';

export const routes: Routes = [
  {
    path: '',
    title: 'Расходы',
    loadComponent: () => import('./features/expenses/expenses').then((m) => m.Expenses),
  },
  { path: '**', redirectTo: '' },
];
