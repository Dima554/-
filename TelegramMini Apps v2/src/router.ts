import {ResetMainButton} from "./tg-ui";

type RouteHandler = () => void;

const routes: Record<string, RouteHandler> = {};

export function route(path: string, handler: RouteHandler) {
    routes[path] = handler;
}

function getRoute(): string {
    const p = new URLSearchParams(location.search);
    let route = p.get('route');
    if (!route) {
        return "/";
    }
    return `/${route}`;
}

function setPageClass(name: string) {
    document.body.classList.remove('page-main', 'page-cart', 'page-pay');
    document.body.classList.add(`page-${name}`);
}

function render() {
    ResetMainButton();
    document.getElementById('go-cart')?.remove();
    document.getElementById('pay-btn')?.remove();
    document.getElementById('app')?.classList.remove('has-bottom-btn');
    const path = getRoute()
    console.log(location.hash)
    const page_class = path.replace('/', '') || 'main';
    setPageClass(page_class);
    const handler = routes[path];

    if (!handler) {
        location.hash = '/';
        return;
    }

    handler();
}

export function GetParam(name: string): string | null {
    return new URLSearchParams(location.search).get(name);
}

export function InitRouter() {
    window.addEventListener('hashchange', render);
    window.addEventListener('popstate', render);
    render();
}

export function GoRoute(route: string, params: Record<string, string> = {}) {
    const url = new URL(location.href);
    url.searchParams.set('route', route);

    Object.entries(params).forEach(([k, v]) => {
        url.searchParams.set(k, v);
    });

    history.pushState({}, '', url.toString());
    // твой render() должен отработать после replaceState — если нет, вызови render() вручную
    window.dispatchEvent(new Event('popstate'));
}


