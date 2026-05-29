interface TelegramWebApp {
    ready(): void;
    expand(): void;
    close(): void;

    initData: string;
    setHeaderColor: any;
    initDataUnsafe: {
        user?: {
            id: number;
            first_name: string;
            last_name?: string;
            username?: string;
            language_code?: string;
        };
    };

    MainButton: {
        show(): void;
        hide(): void;
        setText(text: string): void;
        onClick(cb: () => void): void;
    };

    showAlert(message: string): void;
}

interface Window {
    Telegram: {
        WebApp: TelegramWebApp;
    };
}
