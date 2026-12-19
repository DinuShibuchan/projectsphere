import { Component, inject } from '@angular/core';
import { ToastService } from '../../core/services/toast.service';

@Component({
  selector: 'app-toast-container',
  standalone: true,
  template: `
    <div class="toast-stack" aria-live="polite">
      @for (t of toast.toasts(); track t.id) {
        <div class="toast" [class]="'toast-' + t.type" (click)="toast.dismiss(t.id)">
          <span>{{ t.text }}</span>
        </div>
      }
    </div>
  `,
  styles: [`
    .toast-stack {
      position: fixed;
      top: 1rem;
      right: 1rem;
      z-index: 2000;
      display: flex;
      flex-direction: column;
      gap: 0.5rem;
      max-width: 360px;
    }
    .toast {
      padding: 0.75rem 1rem;
      border-radius: 8px;
      font-weight: 600;
      font-size: 0.85rem;
      box-shadow: 0 10px 15px -3px rgba(0,0,0,0.12);
      cursor: pointer;
    }
    .toast-success { background: #166534; color: #fff; }
    .toast-error   { background: #991b1b; color: #fff; }
    .toast-info    { background: #1e40af; color: #fff; }
  `],
})
export class ToastContainerComponent {
  readonly toast = inject(ToastService);
}
