import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { environment } from '../../../environments/environment';
import { AuthService } from './auth.service';

describe('AuthService', () => {
  let service: AuthService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([])],
    });
    service = TestBed.inject(AuthService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
    localStorage.clear();
  });

  it('stores JWT and user on login and routes by role', () => {
    service.login('alice@alpha.test', 'Password@123').subscribe();

    const req = httpMock.expectOne(`${environment.apiUrl}/auth/login`);
    expect(req.request.method).toBe('POST');
    req.flush({
      data: {
        token: 'jwt-abc',
        user: {
          id: 'u1',
          tenant_id: 't1',
          full_name: 'Alice',
          email: 'alice@alpha.test',
          role: 'ORG_ADMIN',
          is_active: true,
          created_at: new Date().toISOString(),
        },
      },
    });

    expect(service.isAuthenticated()).toBeTrue();
    expect(service.role()).toBe('ORG_ADMIN');
    expect(service.defaultRouteForRole()).toBe('/dashboard');
  });

  it('clears state on logout', () => {
    localStorage.setItem('ps_token', 'tok');
    service.logout();
    expect(localStorage.getItem('ps_token')).toBeNull();
    expect(service.isAuthenticated()).toBeFalse();
  });
});
