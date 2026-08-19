import { HttpClient } from "@angular/common/http";
import { Observable } from "rxjs";
import { User, UserCreateDTO } from "../shared/user.model";
import { environment } from "../environments/envrionment";
import { Injectable } from "@angular/core";


@Injectable({ providedIn: 'root' })
export class UserService {

    private baseUrl = environment.apiUrl + '/users';

    constructor(private http: HttpClient) { }


    getUserById(id: string): Observable<User> {
        return this.http.get<User>(`${this.baseUrl}/id/${id}`);
    }

    getUserByEmail(email: string): Observable<User> {
        return this.http.get<User>(`${this.baseUrl}/email/${email}`);
    }

    getUserByUsername(username: string): Observable<User> {
        return this.http.get<User>(`${this.baseUrl}/username/${username}`);
    }

    createUser(user: UserCreateDTO): Observable<string> {
        return this.http.post<string>(`${this.baseUrl}/create`, user);
    }

    updateUser(user: User): Observable<string> {
        return this.http.put<string>(`${this.baseUrl}/update`, user);
    }

}