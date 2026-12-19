import { HttpClient } from '@angular/common/http';
import { Injectable, computed, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ApiEnvelope, LoginResponse, UserProfile, UserRole } from '../models/api.models';

const TOKEN_KEY = 'ps_token';
const USER_KEY = 'ps_user';

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);

  private readonly _user = signal<UserProfile | null>(this.loadStoredUser());
  private readonly _token = signal<string | null>(localStorage.getItem(TOKEN_KEY));

  readonly user = this._user.asReadonly();
  readonly token = this._token.asReadonly();
  readonly isAuthenticated = computed(() => !!this._token() && !!this._user());
  readonly role = computed(() => this._user()?.role ?? null);
  readonly isSuperAdmin = computed(() => this._user()?.role === 'SUPER_ADMIN');

  login(email: string, password: string): Observable<ApiEnvelope<LoginResponse>> {
    return this.http
      .post<ApiEnvelope<LoginResponse>>(`${environment.apiUrl}/auth/login`, { email, password })
      .pipe(
        tap((res) => {
          localStorage.setItem(TOKEN_KEY, res.data.token);
          localStorage.setItem(USER_KEY, JSON.stringify(res.data.user));
          this._token.set(res.data.token);
          this._user.set(res.data.user);
        })
      );
  }

  refreshMe(): Observable<ApiEnvelope<UserProfile>> {
    return this.http.get<ApiEnvelope<UserProfile>>(`${environment.apiUrl}/auth/me`).pipe(
      tap((res) => {
        localStorage.setItem(USER_KEY, JSON.stringify(res.data));
        this._user.set(res.data);
      })
    );
  }

  logout(): void {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
    this._token.set(null);
    this._user.set(null);
    void this.router.navigate(['/login']);
  }

  hasAnyRole(roles: UserRole[]): boolean {
    const r = this._user()?.role;
    return !!r && roles.includes(r);
  }

  defaultRouteForRole(): string {
    return this.isSuperAdmin() ? '/admin/dashboard' : '/dashboard';
  }

  private loadStoredUser(): UserProfile | null {
    const raw = localStorage.getItem(USER_KEY);
    if (!raw) return null;
    try {
      return JSON.parse(raw) as UserProfile;
    } catch {
      return null;
    }
  }
}
