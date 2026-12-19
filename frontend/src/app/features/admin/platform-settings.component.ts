import { Component, OnInit, inject, signal } from '@angular/core';
import { PlatformSettings } from '../../core/models/api.models';
import { ApiService } from '../../core/services/api.service';

@Component({
  selector: 'app-platform-settings',
  standalone: true,
  template: `
    <div class="page-header">
      <div>
        <h1>Platform Settings</h1>
        <p>Environment-driven platform configuration</p>
      </div>
    </div>
    <div class="card">
      @if (settings()) {
        <table class="data-table">
          <tbody>
            <tr><th>Platform Name</th><td>{{ settings()!.platform_name }}</td></tr>
            <tr><th>Tenant Registration Mode</th><td>{{ settings()!.tenant_signup_mode }}</td></tr>
            <tr><th>Max Attachment Upload</th><td>{{ settings()!.max_upload_mb }} MB</td></tr>
            <tr><th>JWT Expiry</th><td>{{ settings()!.jwt_expiry_hours }} hours</td></tr>
          </tbody>
        </table>
      } @else {
        <div class="state-box">Loading settings...</div>
      }
    </div>
  `,
})
export class PlatformSettingsComponent implements OnInit {
  private readonly api = inject(ApiService);
  readonly settings = signal<PlatformSettings | null>(null);

  ngOnInit(): void {
    this.api.getPlatformSettings().subscribe({
      next: (res) => this.settings.set(res.data),
    });
  }
}
