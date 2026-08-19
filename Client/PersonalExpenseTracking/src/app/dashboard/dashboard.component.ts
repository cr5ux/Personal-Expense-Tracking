import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { ExpenseService } from '../../services/expense.service';
import { BudgetService } from '../../services/budget.service';
import { Budget } from '../../shared/budget.model';
import { Expense } from '../../shared/expense.model';
import { Category } from '../../shared/category.model';
import { CategoryService } from '../../services/category.service';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { AuthService } from '../../services/auth.service';



interface BudgetProgress {
  category: string;
  spent: number;
  limit: number;
  percent: number;
  over: boolean;
}

interface ExpenseByCategory{
  category: string;
  expense : Expense[];
}

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule,RouterLink,ReactiveFormsModule],
  templateUrl: './dashboard.component.html',
  styleUrl: './dashboard.component.css'
})
export class DashboardComponent implements OnInit {

  private fb = inject(FormBuilder);
  private expenseService = inject(ExpenseService)
  private budgetService = inject(BudgetService)
  private categoryService = inject(CategoryService)
  private authService = inject(AuthService)
  private selectedDate : Date=new Date();

  expenses = signal<Expense[]>([]);
  budgets = signal<Budget[]>([]);
  categories = signal<Category[]>([]);
  expenseByCategory = signal<ExpenseByCategory[]>([]);
  loading = signal(false);
  errorMsg = signal<string | null>(null);

  date = new Date();
  month = this.date.getMonth();

  startDate = `${this.date.getFullYear()}-${String(this.month+1).padStart(2, '0')}-01`;


  totalSpent = computed(() => (this.expenses()??[]).reduce((acc, expense) => acc + expense.Amount, 0));
  totalBudget = computed(() => (this.budgets()??[]).reduce((acc, budget) => acc + budget.Amount, 0));
  remaining = computed(() => this.totalBudget() - this.totalSpent());
  
  currentUser = this.authService.currentUser;
  initials = computed(() => {
    const name = this.currentUser()?.Full_Name;
    if (!name) return '?';
      return name
        .split(' ')
        .map(part => part[0])
        .join('')
        .slice(0, 2)
        .toUpperCase();
  });

  budgetProgress = computed<BudgetProgress[]>(() => {
    return (this.categories()??[]).map(category => {
      const spent = (this.expenseByCategory()??[]).filter(expense => expense.category === category.CategoryName).reduce((acc, expense) => acc + (expense.expense??[]).reduce((acc, expense) => acc + expense.Amount, 0), 0);
      const limit = (this.budgets()??[]).find(budget => budget.Amount)?.Amount || 0;
      const percent = limit > 0 ? (spent / limit) * 100 : 0;
      const over = spent > limit;
      return { category: category.CategoryName, spent, limit, percent, over };
    });
  });
 

  ngOnInit(): void {
    this.loadAll();
  }

  form = this.fb.nonNullable.group({
    date: ['', [Validators.required]],
  });
  
  onDateChange() {

      this.expenses.set([]);
      this.budgets.set([]);
      this.categories.set([]);
      this.expenseByCategory.set([]);
      const dateControl = this.form.get('date');

      dateControl?.disable();

      try {
        this.selectedDate = new Date(this.form.value.date!);

        this.startDate = `${this.selectedDate.getFullYear()}-${String(this.selectedDate.getMonth()+1).padStart(2, '0')}-01`;
        this.loadAll();
      } finally {
        dateControl?.enable();
      }
  }
  convertDateToDDMMYYYY(date: string): string {
    const dateObj = new Date(date);
    const day = String(dateObj.getDate()).padStart(2, '0');
    const month = String(dateObj.getMonth()+1).padStart(2, '0');
    const year = dateObj.getFullYear();
    return `${day}-${month}-${year}`;
  }
  
  loadAll(): void {
    this.loading.set(true);
    this.errorMsg.set(null);

    console.log(this.startDate)

    this.expenseService.getExpenseByDate(this.startDate).subscribe({
      next: (data) => this.expenses.set(data),
      error: () => this.errorMsg.set('Failed to load expenses.')
    });

    this.budgetService.getRecentBudget().subscribe({
      next: (data) => {
        this.budgets.set(data);
      },
      error: () => {
        this.errorMsg.set('Failed to load budgets.');
      }
    });

    this.categoryService.getCategories().subscribe({
      next: (data) => {
        this.categories.set(data)
          for (const category of data) {
            this.expenseService.getExpenseByCategory({ Category: category.CategoryID, Date: this.startDate}).subscribe({
              next: (data) => {
                
                  this.expenseByCategory.update(expenseByCategory => [...expenseByCategory, { category: category.CategoryName, expense: data }]);

                },
              error: () => this.errorMsg.set('Failed to load expenses by category.')
            });
          }
          this.loading.set(false);
      },
      error: () => this.errorMsg.set('Failed to load categories.')
    });


  
  }

 


}
