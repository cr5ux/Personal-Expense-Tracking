import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { ExpenseTableComponent } from './expense-table/expense-table.component';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet,ExpenseTableComponent],
  template: '<app-expense-table></app-expense-table> <app-expense-table></app-expense-table> ',
  styleUrl: './app.component.css'
})
export class AppComponent {
  title = 'PersonalExpenseTracking';
}
