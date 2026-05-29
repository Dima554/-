import {calcCartTotal, changeQty, loadCart} from '../services/cart';
import { SetBackButton, SetMainButton, ResetMainButton } from '../tg-ui';
import { GoRoute } from '../router';
import {FetchCartGoods, FetchGoodById, GetProduct} from "../models/product";
import {CreateCartPay} from "../models/cart";


function formatPrice(v: number) {
    return (v / 100).toFixed(2) + ' ₽';
}

export async function RenderCartPage() {
    //setPageClass('cart');
    const twa = window.Telegram.WebApp;

    const app = document.getElementById('app')!;
    const items = loadCart();
    console.log(items);
    console.log(items.length);
    if (items.length === 0) {
        ResetMainButton();
        app.innerHTML = `
          <h2>Корзина</h2>
          <p>Корзина пуста</p>
          <button class="btn" id="back">В каталог</button>`;

        document.getElementById('back')!.onclick = () => GoRoute('/');

    } else {

        let total = 0;

        try {
            const products = await FetchCartGoods(items);
            total = products.reduce((sum, p) => sum + p.cost * p.qty, 0);

            app.innerHTML = `
            <h2>Корзина</h2>

            <div class="list">
              ${products.map(product => `
                        <div class="card row between">
                            <div>
                              <strong>${product.name}</strong><br/>
                              <span class="muted">${formatPrice(product.cost)}</span>
                            </div>

                            <div class="qty">
                              <button class="btn small" data-dec="${product.id}">−</button>
                              <span>${product.qty}</span>
                              <button class="btn small" data-inc="${product.id}">+</button>
                            </div>
                        </div>`).join('')}
            </div>

            <div class="card total">
              <strong>Итого</strong>
              <strong>${formatPrice(total)}</strong>
            </div>`;

            SetMainButton({
                visible: true,
                text: `Оплатить ${formatPrice(total)}`,
                onClick: async () => {
                    SetMainButton({ visible: true, text: 'Подождите...', onClick: () => {} });
                    try {
                        const rps = await CreateCartPay(loadCart());
                        sessionStorage.setItem('pay_link', rps.link);
                        GoRoute('pay');
                    } catch (e) {
                        SetMainButton({ visible: true, text: `Оплатить ${formatPrice(total)}`, onClick: async () => {} });
                        try { twa.showAlert(`Ошибка создания оплаты ${e}`); } catch (_) {}
                    }
                },
            });

            app.onclick = (e) => {
                const el = e.target as HTMLElement;
                if (el.dataset.inc) {
                    changeQty(el.dataset.inc, +1);
                    RenderCartPage();
                }
                if (el.dataset.dec) {
                    changeQty(el.dataset.dec, -1);
                    RenderCartPage();
                }
            };

            SetBackButton(true);

        } catch (err) {
            console.error(err);
            app.innerHTML = `<p style="color:red">Ошибка загрузки корзины</p>`;
        }

    }

    //const total = calcCartTotal();

}