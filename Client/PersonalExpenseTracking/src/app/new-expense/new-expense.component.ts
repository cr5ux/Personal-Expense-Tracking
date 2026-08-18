import { Component, inject, OnInit, signal } from '@angular/core';
import { FormBuilder, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { ExpenseService } from '../../services/expense.service';
import { ReactiveFormsModule } from '@angular/forms';
import { CategoryService } from '../../services/category.service';
import { Category } from '../../shared/category.model';
import { ExpenseCreateDTO } from '../../shared/expense.model';

@Component({
  selector: 'app-new-expense',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink],
  templateUrl: './new-expense.component.html',
  styleUrl: './new-expense.component.css'
})
export class NewExpenseComponent implements OnInit {

  private fb = inject(FormBuilder);
  private expenseService = inject(ExpenseService);
  private categoryService = inject(CategoryService)
  
  private router = inject(Router);

  private expense:ExpenseCreateDTO = {
    Amount: 0,
    Category: '',
    Description: '',
    Date: ''
  }

  submitting = signal(false);
  errorMsg = signal<string | null>(null);
  categories = signal<Category[]>([]);


  form = this.fb.nonNullable.group({
    amount: [0, [Validators.required, Validators.min(0.01)]],
    category: ['', Validators.required],
    description: [''],
    date: [new Date().toISOString().slice(0, 10), Validators.required]
  });

 

  ngOnInit(): void {
    this.categoryService.getCategories().subscribe({
      next: (categories) => {
        this.categories.set(categories);
      },
      error: (err) => {
        this.errorMsg.set(err?.error?.message ?? 'Failed to load categories.');
      }
    });
  }
  onSubmit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.submitting.set(true);
    this.errorMsg.set(null);
    this.expense = {
        Amount: this.form.value.amount ?? 0,
        Category: this.form.value.category ?? '',
        Description: this.form.value.description ?? '',
        Date: this.form.value.date ?? ''
    }

    this.expenseService.createExpense(this.expense).subscribe({
      next: () => {
        this.submitting.set(false);
        this.router.navigate(['/dashboard']);
      },
      error: (err) => {
        this.submitting.set(false);
        this.errorMsg.set(err?.error?.message ?? 'Failed to add expense.');
      }
    });
  }
}