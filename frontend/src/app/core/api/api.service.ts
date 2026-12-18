import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

export const API = '/api/v1';

export type Query = Record<string, string | number | boolean | null | undefined>;

/** Leaves out empty values, so an unset filter is not sent. */
export function toParams(query: Query = {}): HttpParams {
  let params = new HttpParams();
  for (const [key, value] of Object.entries(query)) {
    if (value !== null && value !== undefined && value !== '') {
      params = params.set(key, value);
    }
  }
  return params;
}

/** Thin typed wrapper around HttpClient that all feature services share. */
@Injectable({ providedIn: 'root' })
export class ApiService {
  private readonly http = inject(HttpClient);

  get<T>(path: string, query?: Query): Observable<T> {
    return this.http.get<T>(API + path, { params: toParams(query) });
  }
  post<T>(path: string, body: unknown = null): Observable<T> {
    return this.http.post<T>(API + path, body);
  }
  put<T>(path: string, body: unknown): Observable<T> {
    return this.http.put<T>(API + path, body);
  }
  patch<T>(path: string, body: unknown = null): Observable<T> {
    return this.http.patch<T>(API + path, body);
  }
  delete(path: string): Observable<void> {
    return this.http.delete<void>(API + path);
  }
  blob(path: string): Observable<Blob> {
    return this.http.get(API + path, { responseType: 'blob' });
  }
}
