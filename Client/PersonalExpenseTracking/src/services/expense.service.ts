import { HttpClient } from "@angular/common/http";
import { Observable } from "rxjs";
import { Expense, ExpenseByCateoryRequestDTO, ExpenseCreateDTO } from "../shared/expense.model";
import { environment } from "../environments/envrionment";
import { Injectable } from "@angular/core";


@Injectable({ providedIn: 'root' })
export class ExpenseService {

    private baseUrl = environment.apiUrl + '/expenses';

    constructor(private http: HttpClient) { }

    getAllExpenses(): Observable<Expense[]> {
        return this.http.get<Expense[]>(`${this.baseUrl}/all`);
    }

    getExpenseById(id: string): Observable<Expense> {
        return this.http.get<Expense>(`${this.baseUrl}/id/${id}`);
    }

    getExpenseByDate(date: string): Observable<Expense[]> {
        return this.http.get<Expense[]>(`${this.baseUrl}/date?date=${date}`);
    }

    getExpenseByCategory(request: ExpenseByCateoryRequestDTO): Observable<Expense[]> {
        return this.http.get<Expense[]>(`${this.baseUrl}/category?category=${request.Category}&date=${request.Date}`);
    }

    getExpenseByAmount(amount: number): Observable<Expense[]> {
        return this.http.get<Expense[]>(`${this.baseUrl}/amount?amount=${amount}`);
    }

    getExpenseByReport(): Observable<Expense[]> {
        return this.http.get<Expense[]>(`${this.baseUrl}/report`);
    }

    createExpense(expense: ExpenseCreateDTO): Observable<string> {
        return this.http.post<string>(`${this.baseUrl}/create`, expense);
    }

    updateExpense(expense: Expense): Observable<string> {
        return this.http.put<string>(`${this.baseUrl}/update`, expense);
    }

}