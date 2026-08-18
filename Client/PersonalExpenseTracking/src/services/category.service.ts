import { HttpClient } from "@angular/common/http";
import { Category } from "../shared/category.model";
import { Observable } from "rxjs";
import { environment } from "../environments/envrionment";
import { Injectable } from "@angular/core";


@Injectable({ providedIn: 'root' })
export class CategoryService {

    private baseUrl = environment.apiUrl + '/category';

    constructor(private http: HttpClient) { }

    getCategories(): Observable<Category[]> {
        return this.http.get<Category[]>(`${this.baseUrl}/`);
    }

    getCategoryById(id: string): Observable<Category> {
        return this.http.get<Category>(`${this.baseUrl}/id/${id}`);
    }

    getCategoryByName(name: string): Observable<Category> {
        return this.http.get<Category>(`${this.baseUrl}/name/${name}`);
    }

}
