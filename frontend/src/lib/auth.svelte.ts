import { api } from './api'

export type User = {
    id: number;
    email: string;
    role: 'admin' | 'employee';
    first_name: string;
    last_name: string;
}

class AuthStore {
    user = $state<User | null>(null);
    loading = $state(true);

    async loadCurrentUser() {
        this.loading = true;
        try {
            const res = await api('/api/me');
            if (res.ok) {
                this.user = await res.json();
            } else {
                this.user = null;
            }
        } catch {
            this.user = null;
        } finally {
            this.loading = false;
        }
    }

    async login(email: string, password: string): Promise<boolean> {
        const res = await api('/api/login', {
            method: 'POST',
            body: JSON.stringify({ email, password })
        });
        if (!res.ok) return false;
        await this.loadCurrentUser();
        return true;
    }

    async logout() {
        await api('/api/logout', { method: 'POST' });
        this.user = null;
    }
}


export const auth = new AuthStore();
