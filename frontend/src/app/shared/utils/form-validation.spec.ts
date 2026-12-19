import { FormControl, FormGroup, Validators } from '@angular/forms';
import { ToastService } from '../../core/services/toast.service';
import { validateFormWithToast } from './form-validation';

describe('validateFormWithToast', () => {
  it('shows toast popup with missing field labels when invalid', () => {
    const toast = new ToastService();
    const form = new FormGroup({
      name: new FormControl('', Validators.required),
      email: new FormControl('', [Validators.required, Validators.email]),
    });

    const ok = validateFormWithToast(form, { name: 'Name', email: 'Email' }, toast);
    expect(ok).toBeFalse();
    expect(form.controls.name.touched).toBeTrue();
    expect(toast.toasts().length).toBe(1);
    expect(toast.toasts()[0].text).toContain('Name, Email');
  });

  it('returns true without toast when valid', () => {
    const toast = new ToastService();
    const form = new FormGroup({
      name: new FormControl('Acme', Validators.required),
    });

    expect(validateFormWithToast(form, { name: 'Name' }, toast)).toBeTrue();
    expect(toast.toasts().length).toBe(0);
  });
});
