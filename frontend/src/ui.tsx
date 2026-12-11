import type { ReactNode } from 'react';
import type { Member, Role, TicketEvent } from './api';

const dateTimeFormat = new Intl.DateTimeFormat('ru-RU', {
  day: 'numeric', month: 'long', year: 'numeric', hour: '2-digit', minute: '2-digit',
});
const priceFormat = new Intl.NumberFormat('ru-RU', {
  style: 'currency', currency: 'RUB', minimumFractionDigits: 0, maximumFractionDigits: 0,
});

export const dateTime = (value: string) => dateTimeFormat.format(new Date(value));
export const price = (kopecks: number) => priceFormat.format(kopecks / 100);

export function accountLink(next: string, role?: Role, register = false) {
  const params = new URLSearchParams({ next });
  if (role) params.set('role', role);
  if (register) params.set('mode', 'register');
  return '/account?' + params.toString();
}

export function Brand() {
  return (
    <a className="brand" href="/" aria-label="TicketFlow — афиша">
      <span className="brand-mark" aria-hidden="true"><span /></span>
      <span>Ticket<span className="brand-accent">Flow</span></span>
    </a>
  );
}

export function Header({ member, loading }: { member?: Member; loading: boolean }) {
  const path = location.pathname;
  return (
    <header className="site-header">
      <div className="shell header-inner">
        <Brand />
        <nav className="top-nav" aria-label="Основная навигация">
          <a href="/#afisha" aria-current={path === '/' || path.startsWith('/events/') ? 'page' : undefined}>Афиша</a>
          <a href="/artist" aria-current={path === '/artist' ? 'page' : undefined}>
            {member?.role === 'artist' ? 'Кабинет артиста' : 'Для артистов'}
          </a>
          <a href="/guide" aria-current={path === '/guide' ? 'page' : undefined}>Как проверить</a>
        </nav>
        <a className="button button-outline account-button" href={accountLink(path + location.search)}>
          <span className="account-dot" aria-hidden="true" />
          {loading ? 'Аккаунт' : member ? (member.role === 'artist' ? 'Артист' : 'Покупатель') : 'Войти'}
          {member && <span className="account-switch" aria-hidden="true">↗</span>}
        </a>
      </div>
    </header>
  );
}

export function Footer() {
  return (
    <footer className="site-footer">
      <div className="shell footer-inner">
        <Brand />
        <span>Демо сервиса бронирования билетов</span>
        <a href="/guide">Как проверить <span aria-hidden="true">↗</span></a>
      </div>
    </footer>
  );
}

export function Notice({
  children, kind = 'info',
}: { children: ReactNode; kind?: 'info' | 'error' | 'success' }) {
  return <div className={'notice notice-' + kind} role={kind === 'error' ? 'alert' : 'status'}>{children}</div>;
}

export function Loading({ children }: { children: ReactNode }) {
  return <div className="loading" role="status"><span className="spinner" aria-hidden="true" />{children}</div>;
}

export function Empty({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="empty panel">
      <span className="empty-ticket" aria-hidden="true">✦</span>
      <div><h3>{title}</h3>{children}</div>
    </div>
  );
}

export function EventCard({ event }: { event: TicketEvent }) {
  const date = new Date(event.starts_at);
  const month = new Intl.DateTimeFormat('ru-RU', { month: 'short' }).format(date).replace('.', '');
  return (
    <a className="event-card" href={'/events/' + event.id}>
      <div className={'event-cover cover-' + (event.id % 3)} aria-hidden="true">
        <div className="date-tag"><strong>{date.getDate()}</strong><span>{month}</span></div>
      </div>
      <div className="event-card-body">
        <time dateTime={event.starts_at}>{dateTime(event.starts_at)}</time>
        <h3>{event.name}</h3>
        <div className="event-card-bottom">
          <strong>{price(event.seat_price_cop)}</strong>
          <span className="circle-arrow" aria-hidden="true">↗</span>
        </div>
      </div>
    </a>
  );
}
