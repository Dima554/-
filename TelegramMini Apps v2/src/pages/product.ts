import { FetchGoodById } from "../models/product";
import {addToCart, getCartCount, loadCart} from "../services/cart";
import {SetBackButton, SetMainButton} from "../tg-ui";
import {GoRoute} from "../router";

export async function RenderProductPage() {
    const app = document.getElementById('app')!;
    const params = new URLSearchParams(location.search);
    const id = params.get('id');
    const twa = window.Telegram.WebApp;

    if (!id) {
        app.innerHTML = `<p>Товар не найден</p>`;
        return;
    }

    app.innerHTML = `<p>Загрузка...</p>`;

    try {
        const good = await FetchGoodById(id);

        app.innerHTML = `
            <div class="product-page">
                <h2>${good.name}</h2>
                <p class="muted">${good.article}</p>

                ${good.images?.length ? `
                      <div class="slider">
                          <div class="slider-track">
                              ${good.images.map(src => `
                                  <div class="slide"><img src="${src}" /></div>
                              `).join('')}
                          </div>
                    
                          <div class="slider-dots">
                              ${good.images.map((_, i) => `
                                  <span class="dot ${i === 0 ? 'active' : ''}" data-index="${i}"></span>
                              `).join('')}
                          </div>
                      </div>
                      `
                : ''}

                <p class="price">${formatPrice(good.cost)}</p>
                <p>${good.description || ''}</p>
                ${renderSpecs(good)}
                <div class="p-action">
                    <button class="btn primary" id="add-btn">Добавить в корзину</button>
                </div>
            </div>
        `;

        console.log(good);

        initSlider();

        document.getElementById('add-btn')!.onclick = () => {
            addToCart(good.id);
            SetMainButton(
                getCartCount() > 0
                    ? {
                        visible: true,
                        text: `Корзина (${getCartCount()})`,
                        onClick: () => GoRoute('cart'),
                    }
                    : { visible: false }
            );
            try { twa.showAlert('Товар добавлен в корзину'); } catch (_) {}
        };

        SetBackButton(true);

        SetMainButton(
            getCartCount() > 0
                ? {
                    visible: true,
                    text: `Корзина (${getCartCount()})`,
                    onClick: () => GoRoute('cart'),
                }
                : { visible: false }
        );

    } catch (e) {
        app.innerHTML = `
            <p>Ошибка загрузки товара</p>
            <button onclick="location.reload()">Повторить</button>
        `;
    }
}

function formatPrice(p: number) {
    return (p / 100).toFixed(2) + ' ₽';
}

function initSlider() {
    const track = document.querySelector('.slider-track') as HTMLElement;
    const dots = document.querySelectorAll('.dot');

    if (!track || !dots.length) return;

    track.addEventListener('scroll', () => {
        const index = Math.round(track.scrollLeft / track.clientWidth);

        dots.forEach((dot, i) => {
            dot.classList.toggle('active', i === index);
        });
    });

    dots.forEach((dot) => {
        dot.addEventListener('click', () => {
            const index = Number(dot.getAttribute('data-index'));
            track.scrollTo({
                left: index * track.clientWidth,
                behavior: 'smooth'
            });
        });
    });
}

function renderSpecs(good: any) {
    const rows = [];

    if (good.quantity) {
        rows.push(`
            <tr>
                <td>Количество</td>
                <td>${good.quantity} ${good.uom || ''}</td>
            </tr>
        `);
    }

    if (good.volume && good.volume > 0) {
        rows.push(`
            <tr>
                <td>Объём</td>
                <td>${good.volume} л</td>
            </tr>
        `);
    }

    if (good.weight && good.weight > 0) {
        rows.push(`
            <tr>
                <td>Вес</td>
                <td>${good.weight} кг</td>
            </tr>
        `);
    }

    if (!rows.length) return '';

    return `
        <div class="product-specs">
            <table>
                <tbody>
                    ${rows.join('')}
                </tbody>
            </table>
        </div>
    `;
}


