type MainBtnOpts =
    | { visible: false }
    | { visible: true; text: string; onClick: () => void };

let lastMainHandler: (() => void) | null = null;
let lastBackHandler: (() => void) | null = null;

function tg() {
    return (window as any).Telegram?.WebApp;
}

export function SetMainButton(opts: MainBtnOpts) {
    const webApp = tg();
    const mb = webApp?.MainButton;
    if (!mb) return;

    if (lastMainHandler) {
        if (typeof mb.offClick === 'function') mb.offClick(lastMainHandler);
        lastMainHandler = null;
    }

    if (!opts.visible) {
        if (typeof mb.hide === 'function') mb.hide();
        return;
    }

    if (typeof mb.setText === 'function') mb.setText(opts.text);

    lastMainHandler = opts.onClick;
    if (typeof mb.onClick === 'function') mb.onClick(opts.onClick);

    if (typeof mb.show === 'function') mb.show();
}

export function SetBackButton(enabled: boolean) {
    const webApp = tg();
    const bb = webApp?.BackButton;
    if (!bb) return;

    if (lastBackHandler) {
        if (typeof bb.offClick === 'function') bb.offClick(lastBackHandler);
        lastBackHandler = null;
    }

    if (!enabled) {
        if (typeof bb.hide === 'function') bb.hide();
        return;
    }

    lastBackHandler = () => { history.back(); };
    bb.onClick(lastBackHandler);
    if (typeof bb.show === 'function') bb.show();
}

export function ResetMainButton() {
    const webApp = tg();
    const mb = webApp?.MainButton;
    if (!mb) return;

    if (lastMainHandler) {
        if (typeof mb.offClick === 'function') mb.offClick(lastMainHandler);
        lastMainHandler = null;
    }

    if (typeof mb.hide === 'function') mb.hide();
}