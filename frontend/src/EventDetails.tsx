import { useState } from 'react';
import { api, ApiError, errorText, useQuery, type Member, type Reservation, type Seat, type TicketEvent } from './api';
import { Empty, Loading, Notice, accountLink, dateTime, price } from './ui';

const seatLabels = { available: 'свободно', reserved: 'забронировано', sold: 'продано' };
const seatsPerPage = 80;

export function EventDetails({ eventID, member, sessionLoading, sessionUnavailable }: {
  eventID: number;
  member?: Member;
  sessionLoading: boolean;
  sessionUnavailable: boolean;
}) {
  const events = useQuery<TicketEvent[]>('/events');
  const seats = useQuery<Seat[]>('/events/' + eventID + '/seats');
  const event = events.data?.find((item) => item.id === eventID);
  const [selectedID, setSelectedID] = useState(Number(new URLSearchParams(location.search).get('seat')) || null);
  const [page, setPage] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [sessionExpired, setSessionExpired] = useState(false);
  const selected = seats.data?.find((seat) => seat.id === selectedID && seat.status === 'available');
  const eventPath = '/events/' + eventID;
  const returnPath = eventPath + (selectedID ? '?seat=' + selectedID : '');
  const availableCount = seats.data?.filter((seat) => seat.status === 'available').length ?? 0;
  const pageCount = Math.ceil((seats.data?.length ?? 0) / seatsPerPage);
  const currentPage = Math.min(page, Math.max(0, pageCount - 1));

  async function reserve() {
    if (!selected || busy) return;
    setBusy(true);
    setError('');
    try {
      const booking = await api<Reservation>('/bookings', { method: 'POST', json: { seat_id: selected.id } });
      location.assign('/checkout/' + booking.id);
    } catch (failure) {
      if (failure instanceof ApiError && failure.status === 409) {
        setSelectedID(null);
        setError('Это место уже заняли. Выбери другое свободное место.');
        seats.reload();
      } else {
        if (failure instanceof ApiError && failure.status === 401) setSessionExpired(true);
        setError(errorText(failure, 'Не удалось забронировать место. Обнови список мест и попробуй снова.'));
      }
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="shell inner-page" id="main">
      <a className="back-link" href="/#afisha">← К афише</a>
      {events.loading ? <Loading>Получаем информацию о событии…</Loading> : events.error ? (
        <Notice kind="error">
          {errorText(events.error, 'Не удалось загрузить событие.')}
          <button type="button" className="text-button" onClick={events.reload}>Повторить</button>
        </Notice>
      ) : !event ? (
        <Empty title="Событие не найдено">
          <p>Если его только что опубликовали, обнови каталог.</p>
          <button type="button" className="button button-outline" onClick={events.reload}>Обновить</button>
        </Empty>
      ) : (
        <>
          <div className={'event-banner cover-' + (event.id % 3)}>
            <div className="event-banner-copy">
              <p className="eyebrow"><time dateTime={event.starts_at}>{dateTime(event.starts_at)}</time></p>
              <h1>{event.name}</h1>
              <div className="banner-price">{price(event.seat_price_cop)} <span>за место</span></div>
            </div>
          </div>
          <div className="two-column booking-layout">
            <section className="panel surface seat-panel" aria-labelledby="seat-title">
              <div className="section-head">
                <div><h2 id="seat-title">Выбери место</h2><p>{seats.data ? `Свободно ${availableCount} из ${seats.data.length}` : 'Загружаем схему зала'}</p></div>
                <button type="button" className="button button-outline" onClick={seats.reload} disabled={seats.loading || busy}>Обновить <span aria-hidden="true">↻</span></button>
              </div>
              <ul className="seat-legend" aria-label="Обозначения мест">
                <li><span className="seat-swatch available" />Свободно</li>
                <li><span className="seat-swatch selected" />Выбрано</li>
                <li><span className="seat-swatch reserved" />В брони</li>
                <li><span className="seat-swatch sold" />Продано</li>
              </ul>
              {error && <Notice kind="error">{error}</Notice>}
              {seats.loading ? <Loading>Проверяем места…</Loading> : seats.error ? (
                <Notice kind="error">{errorText(seats.error, 'Не удалось получить места.')}</Notice>
              ) : !seats.data?.length ? (
                <p className="muted">У этого события пока нет мест.</p>
              ) : (
                <div className="seat-map">
                  <div className="stage">СЦЕНА</div>
                  <div className="seats" role="group" aria-label="Места в зале">
                    {seats.data.slice(currentPage * seatsPerPage, (currentPage + 1) * seatsPerPage).map((seat) => (
                      <button
                        key={seat.id}
                        type="button"
                        className={`seat ${selected?.id === seat.id ? 'selected' : seat.status}`}
                        disabled={seat.status !== 'available' || busy}
                        aria-pressed={selected?.id === seat.id}
                        aria-label={`Место ${seat.number}, ${seatLabels[seat.status]}`}
                        onClick={() => { setSelectedID(selected?.id === seat.id ? null : seat.id); setError(''); }}
                      >
                        {seat.number}
                      </button>
                    ))}
                  </div>
                  {pageCount > 1 && (
                    <div className="pagination">
                      <button type="button" className="button button-outline" disabled={currentPage === 0} onClick={() => setPage(currentPage - 1)}>← Назад</button>
                      <span>{currentPage + 1} / {pageCount}</span>
                      <button type="button" className="button button-outline" disabled={currentPage + 1 === pageCount} onClick={() => setPage(currentPage + 1)}>Дальше →</button>
                    </div>
                  )}
                </div>
              )}
            </section>

            <aside className="panel surface order-card">
              <p className="eyebrow">ТВОЙ ВЫБОР</p>
              <h2>{selected ? 'Место ' + selected.number : 'Выбери место'}</h2>
              <p className="muted">{event.name}</p>
              <div className="order-price"><span>Билет</span><strong>{price(event.seat_price_cop)}</strong></div>
              {sessionLoading ? <Loading>Проверяем аккаунт…</Loading> : sessionUnavailable ? (
                <Notice kind="error">Сервис сессий временно недоступен. <a href={returnPath}>Обновить страницу</a></Notice>
              ) : member?.role === 'buyer' && !sessionExpired ? (
                <button type="button" className="button button-primary button-wide" onClick={reserve} disabled={!selected || busy || seats.loading || !!seats.error}>
                  {busy ? 'Бронируем…' : 'Забронировать'} <span aria-hidden="true">→</span>
                </button>
              ) : (
                <a className="button button-primary button-wide" href={accountLink(returnPath, 'buyer')}>
                  Войти как покупатель <span aria-hidden="true">→</span>
                </a>
              )}
              <p className="field-note">После бронирования у тебя будет 10 минут, чтобы начать оплату.</p>
              <details className="inline-help">
                <summary>Как проверить конфликт?</summary>
                <p>Открой событие в обычном и приватном окне и войди как покупатель в обоих. Выбери одно место до бронирования. Подтверди бронь по очереди в каждом окне.</p>
              </details>
            </aside>
          </div>
        </>
      )}
    </main>
  );
}
