import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { provideRouter } from '@angular/router';
import { WebSocketService } from './websocket.service';

describe('WebSocketService', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideRouter([])],
    });
  });

  it('starts disconnected and stays disconnected when no token exists', () => {
    const ws = TestBed.inject(WebSocketService);
    expect(ws.status()).toBe('disconnected');
    ws.connect();
    expect(ws.status()).toBe('disconnected');
  });

  it('disconnect resets status cleanly', () => {
    const ws = TestBed.inject(WebSocketService);
    ws.disconnect();
    expect(ws.status()).toBe('disconnected');
  });
});
