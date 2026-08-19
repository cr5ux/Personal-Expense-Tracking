import { Component, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { AuthService } from '../../services/auth.service';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, RouterLink],
  templateUrl: './login.component.html',
  styleUrl: './login.component.css'
})
export class LoginComponent {
  private fb = inject(FormBuilder);
  private authService = inject(AuthService);
  private router = inject(Router);

  loading = signal(false);
  errorMsg = signal<string | null>(null);

  form = this.fb.nonNullable.group({
    username: ['', [Validators.required]],
    password: ['', [Validators.required, Validators.minLength(8)]]
  });



  onSubmit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.loading.set(true);
    this.errorMsg.set(null);

    const loginRequest = {
      Username: this.form.value.username ?? "",
      Password: this.form.value.password ?? ""
    }

    this.authService.login(loginRequest).subscribe({
      next: () => {
        this.authService.me().subscribe({
          next: () => {
            this.loading.set(false);
            this.router.navigate(['/track/dashboard']);
          },
          error: (err) => {
            this.loading.set(false);
            this.errorMsg.set(err?.error?.message ?? 'Incorrect email or password.');
          }
        });
      },
      error: (err) => {
        this.loading.set(false);
        this.errorMsg.set(err?.error?.message ?? 'Incorrect email or password.');
      }
    });

  }
}