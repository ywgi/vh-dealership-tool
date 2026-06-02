const BASE = 'http://localhost:8080';

export async function api(path: string, init: RequestInit = {}): Promise<Response> {
    return fetch(`${BASE}${path}`, {
        ...init,
        credentials: 'include',
        headers: {
            'Content-Type': 'application/json',
            ...(init.headers  || {})
        }
    });
}