import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, throwError } from 'rxjs';
import { AuthService } from '../services/auth.service';
import { ToastService } from '../services/toast.service';

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(AuthService);
  const toast = inject(ToastService);

  const token = auth.token();
  const authReq = token
    ? req.clone({ setHeaders: { Authorization: `Bearer ${token}` } })
    : req;

  return next(authReq).pipe(
    catchError((err: HttpErrorResponse) => {
      const serverMsg = err.error?.error?.message as string | undefined;
      if (err.status === 401 && !req.url.includes('/auth/login')) {
        toast.error(serverMsg || 'Session expired. Please sign in again.');
        auth.logout();
      } else if (err.status === 403) {
        toast.error(serverMsg || 'You do not have permission for this action.');
      } else if (err.status >= 500) {
        toast.error(serverMsg || 'Server error occurred. Please try again.');
      }
      return throwError(() => err);
    })
  );
};
