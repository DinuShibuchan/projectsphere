import { FormGroup } from '@angular/forms';
import { ToastService } from '../../core/services/toast.service';

/**
 * Marks all controls as touched and displays a toast popup listing any missing
 * or invalid fields. Returns true if the form is valid, false otherwise.
 */
export function validateFormWithToast(
  form: FormGroup,
  labels: Record<string, string>,
  toast: ToastService
): boolean {
  if (form.valid) {
    return true;
  }
  form.markAllAsTouched();
  const missing = Object.entries(labels)
    .filter(([key]) => form.get(key)?.invalid)
    .map(([, label]) => label);
  toast.error(
    missing.length > 0
      ? `Missing or invalid field(s): ${missing.join(', ')}`
      : 'Please complete all required fields.'
  );
  return false;
}
