import { useState, type FormEvent } from 'react';
import { api, errorText, useQuery, type Member, type TicketEvent } from './api';
import { Empty, EventCard, Loading, Notice, accountLink } from './ui';

export function Artist({ member, loading, sessionUnavailable }: {
  member?: Member;
  loading: boolean;
  sessionUnavailable: boolean;
}) {
  return (
    <main className="shell inner-page" id="main">
      <a className="back-link" href="/#afisha">← К афише</a>
      <div className="page-heading">
        <p className="eyebrow">TICKETFLOW ДЛЯ АРТИСТОВ</p>
        <h1>Кабинет артиста</h1>
        <p>Опубликуй событие с нумерованными местами и единой ценой билета.</p>
      </div>
      {loading ? <Loading>Проверяем аккаунт…</Loading> : sessionUnavailable ? (
        <Notice kind="error">Сервис сессий временно недоступен. <a href="/artist">Проверить снова</a></Notice>
      ) : member?.role === 'artist' ? <ArtistWorkspace member={member} /> : (
        <Empty title={member ? 'Нужен аккаунт артиста' : 'Войди как артист'}>
          <p>Войди с аккаунтом артиста. На странице входа есть готовый аккаунт для демонстрации.</p>
          <div className="actions">
            <a className="button button-dark" href={accountLink('/artist', 'artist')}>{member ? 'Сменить аккаунт' : 'Войти как артист'} <span aria-hidden="true">→</span></a>
            <a className="button button-outline" href={accountLink('/artist', 'artist', true)}>Регистрация артиста</a>
          </div>
        </Empty>
      )}
    </main>
  );
}

function ArtistWorkspace({ member }: { member: Member }) {
  const events = useQuery<TicketEvent[]>('/events');
  const myEvents = (events.data ?? []).filter((event) => event.creator_id === member.id).sort((a, b) => b.id - a.id);
  const [createdID, setCreatedID] = useState<number>();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function publish(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const fields = new FormData(form);
    const starts = new Date(String(fields.get('starts')));
    const name = String(fields.get('event-name')).trim();
    const rubles = Number(fields.get('price'));
    const seats = Number(fields.get('seats'));
    setCreatedID(undefined);
    if (!name || !Number.isFinite(starts.getTime()) || starts.getTime() <= Date.now()) {
      setError('Укажи название и дату в будущем.');
      return;
    }
    if (!Number.isInteger(rubles) || rubles < 1 || rubles > 21_474_836 ||
        !Number.isInteger(seats) || seats < 1 || seats > 1000) {
      setError('Укажи цену в целых рублях и количество мест от 1 до 1000.');
      return;
    }
    setError('');
    setBusy(true);
    try {
      const created = await api<{ id: number }>('/events', {
        method: 'POST',
        json: { name, starts_at: starts.toISOString(), seat_price_cop: rubles * 100, seats_amount: seats },
      });
      setCreatedID(created.id);
      form.reset();
      events.reload();
    } catch (failure) {
      setError(errorText(failure, 'Событие не удалось опубликовать. Проверь данные формы.'));
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <div className="two-column artist-layout">
        <section className="panel surface" aria-labelledby="publish-title">
          <h2 id="publish-title">Новое мероприятие</h2>
          <form onSubmit={publish} className="form">
            <label>Название<input name="event-name" placeholder="Например, Вечер живой музыки" required disabled={busy} /></label>
            <label>Дата и время начала<input type="datetime-local" name="starts" required disabled={busy} /><small>Время указывается в часовом поясе твоего устройства.</small></label>
            <div className="form-row">
              <label>Цена билета, ₽<input type="number" name="price" placeholder="1500" min="1" max="21474836" step="1" required disabled={busy} /></label>
              <label>Количество мест<input type="number" name="seats" placeholder="12" min="1" max="1000" step="1" required disabled={busy} /></label>
            </div>
            {error && <Notice kind="error">{error}</Notice>}
            {createdID && (
              <Notice kind="success">Событие опубликовано. <a href={'/events/' + createdID}>Открыть страницу события</a></Notice>
            )}
            <button type="submit" className="button button-primary" disabled={busy}>
              {busy ? 'Публикуем…' : 'Опубликовать событие'} <span aria-hidden="true">→</span>
            </button>
          </form>
        </section>
        <aside className="panel tip-card">
          <span className="tip-mark" aria-hidden="true">✦</span>
          <h3>Пробуешь впервые?</h3>
          <p>Выбери дату в будущем, цену, например 1500 ₽, и 12 мест. После публикации открой событие в другом окне под аккаунтом покупателя.</p>
          <a className="text-link" href="/guide">Пошаговая проверка <span aria-hidden="true">↗</span></a>
        </aside>
      </div>

      <section className="artist-events" aria-labelledby="own-title">
        <div className="section-head">
          <div><h2 id="own-title">Мои мероприятия</h2><p>События, опубликованные с этого аккаунта.</p></div>
          <button type="button" className="button button-outline" onClick={events.reload} disabled={events.loading}>Обновить</button>
        </div>
        {events.loading ? <Loading>Получаем события…</Loading> : events.error ? (
          <Notice kind="error">{errorText(events.error, 'Не удалось получить мероприятия.')}</Notice>
        ) : myEvents.length ? (
          <div className="event-grid">{myEvents.map((event) => <EventCard key={event.id} event={event} />)}</div>
        ) : <Empty title="Здесь появятся твои события"><p>Заполни форму выше и опубликуй первое мероприятие.</p></Empty>}
      </section>
    </>
  );
}
