import { ComponentFixture, TestBed, fakeAsync, tick } from '@angular/core/testing';
import { SearchInputComponent } from './search-input.component';

describe('SearchInputComponent', () => {
  let fixture: ComponentFixture<SearchInputComponent>;
  let comp: SearchInputComponent;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [SearchInputComponent],
    }).compileComponents();
    fixture = TestBed.createComponent(SearchInputComponent);
    comp = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('debounces search input and clears immediately on clear()', fakeAsync(() => {
    const emitted: string[] = [];
    comp.search.subscribe((v) => emitted.push(v));

    comp.onInput('alp');
    expect(emitted.length).toBe(0);
    tick(250);
    expect(emitted).toEqual(['alp']);

    comp.clear();
    expect(comp.value).toBe('');
    expect(emitted).toEqual(['alp', '']);
  }));
});
