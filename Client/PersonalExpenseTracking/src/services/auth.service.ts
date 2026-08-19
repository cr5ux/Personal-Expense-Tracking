import { HttpClient } from "@angular/common/http";
import { Observable, tap } from "rxjs";
import { LoginRequest, User } from "../shared/user.model";
import { Injectable, signal } from "@angular/core";
import { environment } from "../environments/envrionment";


@Injectable({ providedIn: 'root' })
export class AuthService {

    private baseUrl = environment.apiUrl + '/auth';

    private _currentUserId = signal<string | null>(null);
    readonly currentUserId = this._currentUserId.asReadonly();

    private _currentUser = signal<User | null>(null)
    readonly currentUser = this._currentUser.asReadonly();

    constructor(private http: HttpClient) { }

    login(loginRequest: LoginRequest): Observable<LoginRequest> {
        return this.http.post<LoginRequest>(`${this.baseUrl}/login?username=${loginRequest.Username}&password=${loginRequest.Password}`, { withCredentials: true });
    }

    me(): Observable<User> {
        return this.http.get<User>(`${this.baseUrl}/me`, { withCredentials: true }).pipe(
            tap(result => {
                this._currentUserId.set(result.UserID);
                this._currentUser.set(result);
                console.log("result",result);
            })
        );
    }

    logout(): Observable<any> {
        return this.http.post<any>(`${this.baseUrl}/logout`, {}, { withCredentials: true });
    }

    refreshToken(): Observable<any> {
        return this.http.post<any>(`${this.baseUrl}/refresh-token`, {}, { withCredentials: true });
    }
}