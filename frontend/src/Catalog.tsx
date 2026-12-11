import { useState } from 'react';
import { errorText, useQuery, type Member, type TicketEvent } from './api';
import { Empty, EventCard, Loading, Notice, accountLink } from './ui';

export function Catalog({ member }: { member?: Member }) {
  const events = useQuery<TicketEvent[]>('/events');
  const [search, setSearch] = useState('');
  const query = search.trim().toLocaleLowerCase('ru');
  const matches = [...(events.data ?? [])]
    .filter((event) => event.name.toLocaleLowerCase('ru').includes(query))
    .sort((a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at) || a.id - b.id);
  const createLink = member?.role === 'artist' ? '/artist' : accountLink('/artist', 'artist');

  return (
    <main className="shell home" id="main">
      <section className="hero" aria-labelledby="hero-title">
        <div className="hero-art" aria-hidden="true" />
        <div className="hero-content">
          <p className="eyebrow hero-label"><span /> БИЛЕТЫ НА СОБЫТИЯ</p>
          <h1 id="hero-title">Твой вечер.<br /><em>Твоё место.</em></h1>
          <p className="hero-copy">Выбери событие, забронируй место<br className="desktop-break" /> и получи электронный билет.</p>
          <div className="actions">
            <a className="button button-primary" href="#afisha">Смотреть афишу <span aria-hidden="true">↓</span></a>
            <a className="hero-guide" href="/guide">Как попробовать <span aria-hidden="true">↗</span></a>
          </div>
        </div>
      </section>

      <section className="catalog" id="afisha" aria-labelledby="catalog-title">
        <div className="section-head">
          <div><h2 id="catalog-title">Афиша</h2><p>Найди событие и посмотри свободные места.</p></div>
          <label className="search">
            <span className="search-icon" aria-hidden="true" />
            <span className="sr-only">Поиск по названию</span>
            <input type="search" placeholder="Поиск по названию" value={search} onChange={(e) => setSearch(e.target.value)} />
          </label>
        </div>

        {events.loading ? <Loading>Загружаем афишу…</Loading> : events.error ? (
          <Notice kind="error">
            {errorText(events.error, 'Не удалось загрузить афишу.')}
            <button type="button" className="text-button" onClick={events.reload}>Повторить</button>
          </Notice>
        ) : matches.length ? (
          <div className="event-grid">{matches.map((event) => <EventCard key={event.id} event={event} />)}</div>
        ) : query ? (
          <Empty title="События не найдены">
            <p>Попробуй другое название или <button type="button" className="text-button" onClick={() => setSearch('')}>сбрось поиск</button>.</p>
          </Empty>
        ) : (
          <Empty title="Афиша пока пуста">
            <p>Создай первое событие как артист. После публикации его смогут открыть покупатели.</p>
            <a href={createLink} className="button button-dark">Создать мероприятие <span aria-hidden="true">↗</span></a>
          </Empty>
        )}
      </section>
    </main>
  );
}
