import {FetchCartGoods, FetchGoodById, GetProduct} from "../models/product";

type CartItem = { id: string; qty: number };

const CART_KEY = 'cart';

export function loadCart(): CartItem[] {
    try {
        return JSON.parse(localStorage.getItem(CART_KEY) || '[]');
    } catch {
        return [];
    }
}

export function saveCart(items: CartItem[]) {
    localStorage.setItem(CART_KEY, JSON.stringify(items));
}

export function addToCart(productId: string) {
    const items = loadCart();
    const item = items.find(i => i.id === productId);
    if (item) item.qty++;
    else items.push({ id: productId, qty: 1 });
    saveCart(items);
}

export function getCartCount(): number {
    return loadCart().reduce((s, i) => s + i.qty, 0);
}

export function removeFromCart(id: string) {
    saveCart(loadCart().filter(i => i.id !== id));
}

export function changeQty(id: string, delta: number) {
    const items = loadCart();
    const item = items.find(i => i.id === id);
    if (!item) return;

    item.qty += delta;
    if (item.qty <= 0) {
        saveCart(items.filter(i => i.id !== id));
    } else {
        saveCart(items);
    }
}

export function clearCart() {
    saveCart([]);
}

export async function calcCartTotal(): Promise<number> {
    const items = loadCart();
    if (!items.length) return 0;

    const goods = await FetchCartGoods(items);
    console.log(goods);

    return goods.reduce((sum, g) => sum + g.cost * g.qty, 0);
}
