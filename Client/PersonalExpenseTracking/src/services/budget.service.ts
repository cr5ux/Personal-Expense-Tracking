import { HttpClient } from "@angular/common/http";
import { Observable } from "rxjs";
import { Budget, BudgetCreateDTO } from "../shared/budget.model";
import { environment } from "../environments/envrionment";
import { Injectable } from "@angular/core";


@Injectable({ providedIn: 'root' })
export class BudgetService {

    private baseUrl = environment.apiUrl + '/budget';

    constructor(private http: HttpClient) { }

    getBudgets(): Observable<Budget[]> {
        return this.http.get<Budget[]>(this.baseUrl, { withCredentials: true });
    }

    getBudgetById(id: string): Observable<Budget> {
        return this.http.get<Budget>(`${this.baseUrl}/id/${id}`, { withCredentials: true });
    }

    getRecentBudget(): Observable<Budget[]> {
        return this.http.get<Budget[]>(`${this.baseUrl}/recent`, { withCredentials: true });
    }

    createBudget(budget: BudgetCreateDTO): Observable<string> {
        return this.http.post<string>(`${this.baseUrl}/create`, budget, { withCredentials: true });
    }

    updateBudget(budget: Budget): Observable<string> {
        return this.http.put<string>(`${this.baseUrl}/update`, budget, { withCredentials: true });
    }

    getBudgetByAmount(amount: number): Observable<Budget[]> {
        return this.http.get<Budget[]>(`${this.baseUrl}/amount/${amount}`, { withCredentials: true });
    }

    getBudgetByDate(date: string): Observable<Budget[]> {
        return this.http.get<Budget[]>(`${this.baseUrl}/date/${date}`, { withCredentials: true });
    }


}