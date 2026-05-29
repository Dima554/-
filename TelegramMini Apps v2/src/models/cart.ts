import { getAuthToken } from '../services/auth';

interface CartPayResponse {
    link: string;
}

// product_type=0 соответствует ProductTypeProduct на бэкенде
const PRODUCT_TYPE_PRODUCT = 0;

const ORDER_API_BASE =
    location.hostname === 'localhost'
        ? 'http://127.0.0.1:3031'
        : '/api/order';

function authHeaders(): Record<string, string> {
    const token = getAuthToken();
    return token ? { Authorization: `Bearer ${token}` } : {};
}

export async function CreateCartPay(
    items: { id: string; qty: number }[],
): Promise<CartPayResponse> {
    const body = items.map(i => ({
        id: i.id,
        quantity: i.qty,
        product_type: PRODUCT_TYPE_PRODUCT,
    }));

    const res = await fetch(`${ORDER_API_BASE}/v1/order`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            ...authHeaders(),
        },
        body: JSON.stringify(body),
    });

    if (!res.ok) {
        throw new Error(`Order create failed: ${res.status}`);
    }

    const data = await res.json();
    if (!data.Success || !data.Data) {
        throw new Error(data.Error || 'Order create failed');
    }

    return { link: data.Data };
}
