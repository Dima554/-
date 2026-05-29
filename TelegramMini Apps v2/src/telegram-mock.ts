declare global {
    interface Window {
        // @ts-ignore
        Telegram?: any;
    }
}

export function installTelegramMock() {
    if (window.Telegram?.WebApp) return;

    console.warn('[TMA MOCK] Telegram WebApp mock enabled');

    const mainButton = {
        text: '',
        visible: false,
        onClickHandler: null as null | (() => void),

        setText(text: string) {
            this.text = text;
            console.log('[TMA MOCK] MainButton.setText:', text);
        },

        show() {
            this.visible = true;
            renderMainButton();
        },

        hide() {
            this.visible = false;
            renderMainButton();
        },

        onClick(cb: () => void) {
            this.onClickHandler = cb;
            renderMainButton();
        }
    };

    function renderMainButton() {
        let btn = document.getElementById('__tg_main_btn');

        if (!btn) {
            btn = document.createElement('button');
            btn.id = '__tg_main_btn';
            btn.style.cssText = `
        position: fixed;
        left: 16px;
        right: 16px;
        bottom: 16px;
        height: 48px;
        border-radius: 12px;
        border: none;
        background: #2ea6ff;
        color: white;
        font-size: 16px;
        font-weight: 600;
        z-index: 9999;
      `;
            document.body.appendChild(btn);
        }

        if (!mainButton.visible) {
            btn.style.display = 'none';
            return;
        }

        btn.style.display = 'block';
        btn.textContent = mainButton.text || 'Main Button';
        btn.onclick = () => mainButton.onClickHandler?.();
    }

    window.Telegram = {
        WebApp: {
            initData: 'mock_init_data',
            initDataUnsafe: {
                user: {
                    id: 123456789,
                    first_name: 'Dev',
                    last_name: 'User',
                    username: 'dev_user',
                    language_code: 'ru'
                }
            },

            ready() {
                console.log('[TMA MOCK] ready()');
            },

            expand() {
                console.log('[TMA MOCK] expand()');
            },

            close() {
                console.log('[TMA MOCK] close()');
                alert('[TMA MOCK] WebApp closed');
            },

            showAlert(message: string) {
                alert('[TMA MOCK] ' + message);
            },

            MainButton: mainButton
        }
    };
}
