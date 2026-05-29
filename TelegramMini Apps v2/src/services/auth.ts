const USER_API_BASE =
    location.hostname === 'localhost'
        ? 'http://127.0.0.1:3033'
        : '/api/user';

const JWT_KEY = 'jwt_token';

export async function initAuth(): Promise<void> {
    if (sessionStorage.getItem(JWT_KEY)) return;

    const twa = window.Telegram?.WebApp;
    if (!twa?.initData) return;

    try {
        const res = await fetch(`${USER_API_BASE}/v1/auth/telegram`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ init_data: twa.initData }),
        });

        if (!res.ok) return;

        const data = await res.json();
        if (data.Success && data.Data) {
            sessionStorage.setItem(JWT_KEY, data.Data);
        }
    } catch {
        // auth failed
    }
}

export function getAuthToken(): string | null {
    return sessionStorage.getItem(JWT_KEY);
}
