import { SetMainButton } from '../tg-ui';
import {GetParam, GoRoute} from "../router";



export function RenderPaymentPage() {
    const twa = window.Telegram.WebApp;
    twa.MainButton.hide();

    const link = sessionStorage.getItem("pay_link");
    if (!link) { GoRoute("/"); return; }

    twa?.setHeaderColor?.("#202020");
    SetMainButton({ visible: false });

    if (!link) {
        document.getElementById('app')!.innerHTML = `
             <p>Ссылка оплаты не найдена</p>
            <button class="btn" id="back">Назад</button>`;
        document.getElementById('back')!.onclick = () => GoRoute('cart');
        return;
    }

    document.getElementById('app')!.innerHTML = `
        <h2 class="page-header">Оплата</h2>
        <iframe src="${decodeURIComponent(link)}" style="width:100%;height:600px;border:none" allow="payment"></iframe>`;
}
