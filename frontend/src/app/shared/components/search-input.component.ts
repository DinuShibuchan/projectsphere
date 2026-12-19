import { Component, EventEmitter, Input, Output } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { Subject, debounceTime, distinctUntilChanged } from 'rxjs';

@Component({
  selector: 'app-search-input',
  standalone: true,
  imports: [FormsModule],
  template: `
    <div class="search-box">
      <input
        type="text"
        [placeholder]="placeholder"
        [ngModel]="value"
        (ngModelChange)="onInput($event)"
      />
      @if (value) {
        <button
          type="button"
          class="clear-btn"
          aria-label="Clear search"
          title="Clear search"
          (click)="clear()"
        >
          ✕
        </button>
      }
    </div>
  `,
  styles: [`
    .search-box {
      position: relative;
      display: inline-flex;
      align-items: center;
      min-width: 240px;
      flex: 1;
      max-width: 340px;
    }
    input {
      width: 100%;
      padding: 0.5rem 2rem 0.5rem 0.75rem;
      border: 1px solid var(--ps-border);
      border-radius: 8px;
      font: inherit;
      background: #fff;
      color: var(--ps-text);
    }
    .clear-btn {
      position: absolute;
      right: 0.45rem;
      background: transparent;
      border: none;
      color: var(--ps-text-muted);
      cursor: pointer;
      padding: 0.2rem 0.35rem;
      border-radius: 4px;
      font-size: 0.8rem;
      line-height: 1;
      &:hover {
        color: var(--ps-text);
        background: #f1f5f9;
      }
    }
  `],
})
export class SearchInputComponent {
  @Input() value = '';
  @Input() placeholder = 'Search...';
  @Output() valueChange = new EventEmitter<string>();
  @Output() search = new EventEmitter<string>();

  private readonly input$ = new Subject<string>();

  constructor() {
    this.input$
      .pipe(debounceTime(250), distinctUntilChanged(), takeUntilDestroyed())
      .subscribe((term) => this.search.emit(term));
  }

  onInput(val: string): void {
    this.value = val;
    this.valueChange.emit(val);
    this.input$.next(val);
  }

  clear(): void {
    this.value = '';
    this.valueChange.emit('');
    this.search.emit('');
  }
}
