import {GoRoute, InitRouter, route} from './router';
import { RenderPaymentPage } from './pages/pay';
import { RenderMainPage } from './pages/main';
import { RenderCatalogPage } from './pages/catalog';
import { RenderProductPage } from './pages/product';
import { RenderCartPage } from './pages/cart';

import { installTelegramMock } from './telegram-mock';
import {getCartCount} from "./services/cart";
import {SetMainButton} from "./tg-ui";
import { initAuth } from './services/auth';


const twa = window.Telegram.WebApp;

// 🔒 ЗАЩИТА ОТ ПОВТОРНОЙ ИНИЦИАЛИЗАЦИИ
if ((window as any).__APP_INITIALIZED__) {
    console.log('[APP] already initialized');
} else {
    (window as any).__APP_INITIALIZED__ = true;
    bootstrap();
}

async function bootstrap() {
    // 1️⃣ если не в Telegram — ставим mock
    if (!twa?.initData) {
        installTelegramMock();
    }

    // 2️⃣ теперь гарантированно есть Telegram.WebApp
    const tg = window.Telegram.WebApp;

    // 3️⃣ получаем JWT через Telegram initData
    await initAuth();

    // 4️⃣ init вызываем РОВНО ОДИН РАЗ
    init(tg);
}

function init(tg: any) {
    tg.ready();
    tg.expand();

    route('/', RenderCatalogPage);
    route('/pay', RenderPaymentPage);
    route('/cart', RenderCartPage);
    route('/product', RenderProductPage);


    InitRouter();

    //const tg = Telegram.WebApp;
    const count = getCartCount();

    SetMainButton(
        count > 0
            ? { visible: true, text: `Корзина (${count})`, onClick: () => GoRoute('cart') }
            : { visible: false }
    );
}


