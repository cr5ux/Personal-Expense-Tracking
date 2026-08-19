import { Component, inject, signal } from '@angular/core';
import { AbstractControl, FormBuilder, ReactiveFormsModule, ValidationErrors, ValidatorFn, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { UserService } from '../../services/user.service';
import { RouterLink } from '@angular/router';
import { UserCreateDTO } from '../../shared/user.model';

@Component({
  selector: 'app-signup',
  standalone: true,
  imports: [ReactiveFormsModule, RouterLink],
  templateUrl: './signup.component.html',
  styleUrl: './signup.component.css'
})
export class SignupComponent {
  private fb = inject(FormBuilder);
  private userService = inject(UserService);
  private router = inject(Router);

  private userCreateDTO: UserCreateDTO = {
    Full_Name: "",
    Email: "",
    Username: "",
    Password: ""
  }
  loading = signal(false);
  errorMsg = signal<string | null>(null);

  form = this.fb.nonNullable.group({
    fullname: ['', [Validators.required]],
    email: ['', [Validators.required, Validators.email]],
    username: ['', [Validators.required]],
    password: ['', [Validators.required, Validators.minLength(8)]],
    confirmPassword: ['', [Validators.required, Validators.minLength(8)]]

  },
    { validators: passwordsMatchValidator() }
  );



  onSubmit(): void {

    console.log("form value", this.form.value);
    if (this.form.invalid) {
      return this.form.markAllAsTouched()
    }

    this.loading.set(true)
    this.errorMsg.set(null);

    this.userCreateDTO = {
      Full_Name: this.form.value.fullname!,
      Email: this.form.value.email!,
      Username: this.form.value.username!,
      Password: this.form.value.password!,
    }

    this.userService.createUser(this.userCreateDTO).subscribe({
      next: () => {
        this.loading.set(false);
        this.router.navigate(['/']);
      },
      error: (err) => {
        this.loading.set(false);
        this.errorMsg.set(err?.error?.message ?? 'Incorrect email or password.');
      }
    });

  }
}

function passwordsMatchValidator(): ValidatorFn {
  return (group: AbstractControl): ValidationErrors | null => {
    const password = group.get('password')?.value;
    const confirmPassword = group.get('confirmPassword')?.value;
    return password === confirmPassword ? null : { passwordsMismatch: true };
  };
}