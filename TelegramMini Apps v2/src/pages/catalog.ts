import { FetchGoods, PAGE_LIMIT } from '../models/product';
import { addToCart, getCartCount } from '../services/cart';
import { SetBackButton, SetMainButton } from '../tg-ui';
import { GoRoute } from '../router';

function formatPrice(p: number) {
    return (p / 100).toFixed(2) + ' ₽';
}

function updateCartBtn(count: number) {
    SetMainButton(
        count > 0
            ? { visible: true, text: `Корзина (${count})`, onClick: () => GoRoute('cart') }
            : { visible: false }
    );
}

export async function RenderCatalogPage() {
    const twa = window.Telegram.WebApp;
    const app = document.getElementById('app')!;

    let currentQuery = '';
    let currentOffset = 0;
    let debounceTimer: ReturnType<typeof setTimeout> | null = null;

    async function load() {
        const grid = document.getElementById('catalog-grid');
        if (grid) grid.innerHTML = `<p class="loading">Загрузка...</p>`;

        try {
            const goods = await FetchGoods(currentQuery, currentOffset);
            const hasPrev = currentOffset > 0;
            const hasNext = goods.length === PAGE_LIMIT;

            if (grid) {
                if (goods.length === 0) {
                    grid.innerHTML = `<p class="muted">Товары не найдены</p>`;
                } else {
                    grid.innerHTML = goods.map(good => `
                        <div class="card" data-good="${good.id}">
                            <div class="img-wrap">
                                ${good.images?.length > 0
                                    ? `<img src="${good.images[0]}" alt="${good.name}" loading="lazy" />`
                                    : `<img src="https://dummyimage.com/150x150/ffffff/08091a" alt="${good.name}" loading="lazy" />`
                                }
                            </div>
                            <h3>${good.name}</h3>
                            <p class="muted">Артикул: ${good.article}</p>
                            <div class="row">
                                <strong>${formatPrice(good.cost)}</strong>
                                <button class="btn primary" data-add="${good.id}">В корзину</button>
                                <button class="btn primary" data-id="${good.id}" data-open>Подробнее</button>
                            </div>
                        </div>
                    `).join('');
                }
            }

            const pagination = document.getElementById('catalog-pagination');
            if (pagination) {
                const page = Math.floor(currentOffset / PAGE_LIMIT) + 1;
                pagination.innerHTML = `
                    <button class="btn" id="prev-page" ${!hasPrev ? 'disabled' : ''}>← Назад</button>
                    <span class="muted">Стр. ${page}</span>
                    <button class="btn" id="next-page" ${!hasNext ? 'disabled' : ''}>Вперёд →</button>
                `;
                document.getElementById('prev-page')?.addEventListener('click', () => {
                    currentOffset = Math.max(0, currentOffset - PAGE_LIMIT);
                    load();
                });
                document.getElementById('next-page')?.addEventListener('click', () => {
                    currentOffset += PAGE_LIMIT;
                    load();
                });
            }

            updateCartBtn(getCartCount());
        } catch (err) {
            console.error(err);
            if (grid) grid.innerHTML = `
                <p style="color:red">Ошибка загрузки товаров</p>
                <button class="btn" id="retry">Повторить</button>
            `;
            document.getElementById('retry')?.addEventListener('click', load);
        }
    }

    // Первоначальный рендер каркаса
    app.innerHTML = `
        <h2>Каталог</h2>
        <div class="search-wrap">
            <input id="catalog-search" class="input" type="text" placeholder="Поиск товаров..." value="${currentQuery}" />
        </div>
        <div id="catalog-grid"></div>
        <div id="catalog-pagination" class="pagination"></div>
    `;

    document.getElementById('catalog-search')!.addEventListener('input', (e) => {
        const val = (e.target as HTMLInputElement).value.trim();
        if (debounceTimer) clearTimeout(debounceTimer);
        debounceTimer = setTimeout(() => {
            currentQuery = val;
            currentOffset = 0;
            load();
        }, 400);
    });

    app.onclick = (e) => {
        const el = e.target as HTMLElement;

        const addBtn = el.closest('[data-add]') as HTMLElement | null;
        if (addBtn) {
            const id = addBtn.getAttribute('data-add')!;
            addToCart(id);
            const newCount = getCartCount();
            updateCartBtn(newCount);
            const version = parseFloat(twa.version || '6.0');
            if (version >= 6.2 && typeof twa.showAlert === 'function') {
                try { twa.showAlert('Товар добавлен в корзину'); } catch (_) {}
            }
            return;
        }

        const openBtn = el.closest('[data-open]') as HTMLElement | null;
        if (openBtn) {
            const id = openBtn.getAttribute('data-id')!;
            GoRoute('product', { id });
        }
    };

    SetBackButton(false);
    updateCartBtn(getCartCount());

    await load();
}
