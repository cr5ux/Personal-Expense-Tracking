import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { BudgetService } from '../../services/budget.service';
import { BudgetCreateDTO } from '../../shared/budget.model';

@Component({
  selector: 'app-budget',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink],
  templateUrl: './budget.component.html',
  styleUrl: './budget.component.css'
})
export class BudgetComponent {

  private fb = inject(FormBuilder);
  private budgetService = inject(BudgetService);
  private router = inject(Router);


  private budgetRequest: BudgetCreateDTO = {
    SetDate: "",
    Amount: 0
  }

  loading = signal(false);
  errorMsg = signal<string | null>(null);

  form = this.fb.nonNullable.group({
    setDate: ['', [Validators.required]],
    amount: ['', [Validators.required, Validators.minLength(8)]]
  });



  onSubmit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.loading.set(true);
    this.errorMsg.set(null);
    const date = new Date(this.form.value.setDate ?? "");
    const setDate = `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-01`;

    this.budgetRequest = {
      SetDate: setDate,
      Amount: parseFloat(this.form.value.amount!)
    }

    this.budgetService.createBudget(this.budgetRequest).subscribe({
      next: () => {
        this.loading.set(false);
        this.router.navigate(['/track/dashboard']);
      },
      error: (err) => {
        this.loading.set(false);
        this.errorMsg.set(err?.error?.message ?? 'Failed to create budget');
      }
    });

  }

}
