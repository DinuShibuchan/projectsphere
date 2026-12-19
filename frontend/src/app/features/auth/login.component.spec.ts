import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { LoginComponent } from './login.component';

describe('LoginComponent', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [LoginComponent],
      providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([])],
    }).compileComponents();
  });

  it('validates required email and password fields', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    const comp = fixture.componentInstance;
    fixture.detectChanges();

    expect(comp.form.invalid).toBeTrue();
    comp.form.controls.email.setValue('invalid-email');
    expect(comp.form.controls.email.invalid).toBeTrue();

    comp.form.controls.email.setValue('admin@acme.com');
    comp.form.controls.password.setValue('Password@123');
    expect(comp.form.valid).toBeTrue();
  });
});
