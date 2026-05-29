import { getAuthToken } from '../services/auth';

export interface Product {
    id: string;
    title: string;
    description?: string;
    price: number; // в копейках
    currency: 'RUB';
}

export interface ProductModel {
    id: string;
    article: string;
    name: string;
    volume?: number;
    weight?: number;
    cost: number;
    uom: string;
    code: string;
    images: string[];
    description?: string;
    quantity: number;
}

const ORDER_API_BASE =
    location.hostname === 'localhost'
        ? 'http://127.0.0.1:3031'
        : '/api/order';

function authHeaders(): Record<string, string> {
    const token = getAuthToken();
    return token ? { Authorization: `Bearer ${token}` } : {};
}

function mapProduct(raw: any): ProductModel {
    return {
        id: raw.ID ?? raw.id ?? '',
        article: raw.Article ?? raw.article ?? '',
        name: raw.Name ?? raw.name ?? '',
        volume: raw.Volume ?? raw.volume,
        weight: raw.Weight ?? raw.weight,
        cost: raw.Cost ?? raw.cost ?? 0,
        uom: raw.Uom ?? raw.uom ?? '',
        code: raw.Code ?? raw.code ?? '',
        images: raw.Images ?? raw.images ?? [],
        description: raw.Description ?? raw.description,
        quantity: raw.Quantity ?? raw.quantity ?? 0,
    };
}

export const PAGE_LIMIT = 20;

export async function FetchGoods(query = '', offset = 0): Promise<ProductModel[]> {
    const res = await fetch(`${ORDER_API_BASE}/v1/product/all`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            Accept: 'application/json',
            ...authHeaders(),
        },
        body: JSON.stringify({ limit: PAGE_LIMIT, offset, query }),
    });

    if (!res.ok) {
        throw new Error(`Goods API error: ${res.status}`);
    }

    const data = await res.json();
    const rows: any[] = data.Data ?? [];
    return rows.map(mapProduct);
}

export async function FetchGoodById(id: string): Promise<ProductModel> {
    const res = await fetch(`${ORDER_API_BASE}/v1/product/${encodeURIComponent(id)}`, {
        method: 'GET',
        headers: {
            Accept: 'application/json',
            ...authHeaders(),
        },
    });

    if (!res.ok) {
        throw new Error(`Goods API error: ${res.status}`);
    }

    const data = await res.json();
    if (!data.Success || !data.Data) {
        throw new Error('Product not found');
    }

    return mapProduct(data.Data);
}

export async function FetchCartGoods(items: { id: string; qty: number }[]): Promise<(ProductModel & { qty: number })[]> {
    const result: (ProductModel & { qty: number })[] = [];

    for (const item of items) {
        try {
            const good = await FetchGoodById(item.id);
            result.push({ ...good, qty: item.qty });
        } catch (e) {
            console.warn('Failed to load good', item.id, e);
        }
    }

    return result;
}

export const PRODUCTS: Product[] = [
    {
        id: 'sub_1m',
        title: 'Подписка на 1 месяц',
        description: 'Доступ ко всем функциям на 30 дней',
        price: 9900,
        currency: 'RUB',
    },
    {
        id: 'sub_3m',
        title: 'Подписка на 3 месяца',
        description: 'Выгоднее на 15%',
        price: 24900,
        currency: 'RUB',
    },
];

export function GetProduct(id: string): Product | undefined {
    return PRODUCTS.find(p => p.id === id);
}
