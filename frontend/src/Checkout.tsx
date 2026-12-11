import { useEffect, useState } from 'react';
import { api, ApiError, errorText } from './api';
import { Empty, Loading, Notice, accountLink, dateTime, price } from './ui';

export interface CheckoutStatus {
  booking_id: number;
  booking_status: 'active' | 'paid' | 'expired';
  expires_at: string;
  event_id: number;
  event_name: string;
  starts_at: string;
  seat_number: number;
  seat_price_cop: number;
  attempt: { id: number; status: 'pending' | 'success' | 'denied'; retrying: boolean } | null;
  ticket_id: number | null;
}

type ReadStatus = (bookingID: number, signal: AbortSignal) => Promise<CheckoutStatus>;

function useCheckout(bookingID: number, readStatus: ReadStatus) {
  const [snapshot, setSnapshot] = useState<CheckoutStatus>();
  const [error, setError] = useState<ApiError>();
  const [loading, setLoading] = useState(true);
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout>;

    async function read() {
      try {
        const status = await readStatus(bookingID, controller.signal);
        if (controller.signal.aborted) return;
        setSnapshot(status);
        setError(undefined);
        if (status.attempt?.status === 'pending' ||
            (status.booking_status === 'active' && Date.parse(status.expires_at) > Date.now())) {
          timer = setTimeout(read, 1500);
        }
      } catch (failure) {
        if (controller.signal.aborted) return;
        const problem = failure instanceof ApiError ? failure : new ApiError(0, 'network error');
        setError(problem);
        if (problem.status === 0 || problem.status >= 500) timer = setTimeout(read, 3000);
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    void read();
    return () => {
      controller.abort();
      clearTimeout(timer);
    };
  }, [bookingID, revision, readStatus]);

  return { snapshot, error, loading, reload: () => setRevision((n) => n + 1) };
}

export function Checkout({ bookingID, readStatus }: { bookingID: number; readStatus: ReadStatus }) {
  const { snapshot, error, loading, reload } = useCheckout(bookingID, readStatus);
  const [now, setNow] = useState(Date.now);
  const [submitting, setSubmitting] = useState(false);
  const [awaitingStatus, setAwaitingStatus] = useState(false);
  const [submitError, setSubmitError] = useState('');
  const [submittedFrom, setSubmittedFrom] = useState<number | null>(null);

  useEffect(() => {
    const interval = setInterval(() => setNow(Date.now()), 500);
    return () => clearInterval(interval);
  }, []);

  const attempt = snapshot?.attempt;
  const currentAttempt = attempt?.id ?? null;
  const newAttemptObserved = currentAttempt !== submittedFrom;
  const waiting = attempt?.status === 'pending' || (awaitingStatus && !newAttemptObserved);
  const seconds = snapshot ? Math.max(0, Math.ceil((Date.parse(snapshot.expires_at) - now) / 1000)) : 0;
  const expired = snapshot?.booking_status === 'expired' || seconds === 0;
  const denied = attempt?.status === 'denied' && !waiting;
  const paid = snapshot?.booking_status === 'paid' || attempt?.status === 'success';
  const terminalError = error?.status === 401 || error?.status === 403 || error?.status === 404;

  async function pay() {
    if (!snapshot || submitting || waiting || expired || paid || error) return;
    setSubmitting(true);
    setSubmitError('');
    setSubmittedFrom(currentAttempt);
    setAwaitingStatus(false);
    try {
      const result = await api<{ id: number; status: 'pending' | 'success' | 'denied' }>(
        `/bookings/${bookingID}/payment-attempts`,
        {
          method: 'POST',
          headers: { 'Idempotency-Key': `web-${bookingID}-after-${currentAttempt ?? 0}` },
        },
      );
      setAwaitingStatus(result.id !== currentAttempt);
    } catch (failure) {
      setSubmitError(errorText(failure, 'Не удалось начать оплату. Проверяем состояние брони.'));
    } finally {
      reload();
      setSubmitting(false);
    }
  }

  return (
    <main className="shell inner-page" id="main">
      <a className="back-link" href={snapshot ? '/events/' + snapshot.event_id : '/#afisha'}>← {snapshot ? 'К выбору мест' : 'К афише'}</a>
      <div className="page-heading">
        <p className="eyebrow">БРОНЬ №{bookingID}</p>
        <h1>Оплата билета</h1>
      </div>
      {terminalError ? (
        <Empty title={error?.status === 401 ? 'Войди, чтобы открыть бронь' : 'Бронь недоступна'}>
          <p>Открой бронь из аккаунта покупателя, который её создал.</p>
          <a className="button button-dark" href={accountLink('/checkout/' + bookingID, 'buyer')}>Войти как покупатель</a>
        </Empty>
      ) : loading ? (
        <Loading>Получаем состояние брони…</Loading>
      ) : !snapshot ? (
        <Notice kind="error">
          {errorText(error, 'Не удалось получить состояние брони.')}
          <button type="button" className="text-button" onClick={reload}>Повторить</button>
        </Notice>
      ) : (
        <div className="two-column checkout-layout">
          <section className="panel surface checkout-main" aria-labelledby="payment-title">
            <ol className="checkout-steps" aria-label="Этапы покупки">
              <li className="step-done">Выбор места</li>
              <li className={paid ? 'step-done' : 'step-current'} aria-current={paid ? undefined : 'step'}>Оплата</li>
              <li className={paid ? 'step-current' : undefined} aria-current={paid ? 'step' : undefined}>Билет</li>
            </ol>
            {paid ? (
              <>
                <h2 id="payment-title">Оплата прошла</h2>
                <p className="muted">Место подтверждено. Сохрани номер электронного билета.</p>
                {snapshot.ticket_id !== null ? (
                  <div className="issued-ticket">
                    <span>ЭЛЕКТРОННЫЙ БИЛЕТ</span>
                    <strong>Билет №{snapshot.ticket_id}</strong>
                    <p>{snapshot.event_name} · место {snapshot.seat_number}</p>
                  </div>
                ) : <Notice kind="error">Не удалось получить номер билета. <button className="text-button" onClick={reload}>Обновить</button></Notice>}
                <a className="button button-dark" href="/#afisha">Вернуться к афише <span aria-hidden="true">→</span></a>
              </>
            ) : waiting ? (
              <>
                <h2 id="payment-title">Проверяем оплату</h2>
                <Loading>{attempt?.retrying ? 'Повторяем запрос к платёжному симулятору' : 'Ждём ответ от платёжного симулятора'}</Loading>
                <p className="muted">{expired ? 'Время брони вышло. Место удерживается до итога начатой оплаты.' : 'Место удерживается, пока идёт проверка. Статус обновляется автоматически.'}</p>
                {attempt?.retrying && <Notice>Ответ задерживается. Оставь страницу открытой и дождись итогового статуса.</Notice>}
              </>
            ) : expired ? (
              <>
                <h2 id="payment-title">Срок брони истёк</h2>
                <Notice>{denied ? 'Платёж отклонён. Время на новую попытку закончилось.' : 'Время на оплату закончилось.'} Выбери свободное место и забронируй снова.</Notice>
                <a className="button button-primary" href={'/events/' + snapshot.event_id}>Выбрать место <span aria-hidden="true">→</span></a>
              </>
            ) : (
              <>
                <h2 id="payment-title">{denied ? 'Оплата отклонена' : 'Место забронировано'}</h2>
                <p className="muted">{denied ? 'Можно попробовать ещё раз, пока действует бронь.' : 'Нажми «Оплатить», чтобы запустить проверку в платёжном симуляторе.'}</p>
                <div className={'timer-card' + (seconds <= 60 ? ' timer-urgent' : '')}>
                  <span>Осталось до конца брони</span>
                  <strong role="timer" aria-label="Время до конца брони">{String(Math.floor(seconds / 60)).padStart(2, '0')}:{String(seconds % 60).padStart(2, '0')}</strong>
                </div>
                <button type="button" className="button button-primary" onClick={pay} disabled={submitting || !!error}>
                  {submitting ? 'Отправляем…' : denied ? 'Повторить оплату' : 'Оплатить'} <span aria-hidden="true">→</span>
                </button>
              </>
            )}
            {error && <Notice kind="error">Связь с TicketFlow прервалась. Повторяем запрос статуса. <button className="text-button" onClick={reload}>Проверить сейчас</button></Notice>}
            {submitError && !paid && !waiting && !expired && !newAttemptObserved && <Notice kind="error">{submitError}</Notice>}
          </section>
          <aside className="panel surface order-card">
            <p className="eyebrow">ДЕТАЛИ БРОНИ</p>
            <h2>{snapshot.event_name}</h2>
            <dl className="order-details">
              <div><dt>Начало</dt><dd>{dateTime(snapshot.starts_at)}</dd></div>
              <div><dt>Место</dt><dd>№{snapshot.seat_number}</dd></div>
            </dl>
            <div className="order-price"><span>Сумма</span><strong>{price(snapshot.seat_price_cop)}</strong></div>
            <details className="inline-help">
              <summary>Как проверить оплату?</summary>
              <p>Оплата проходит через симулятор. При отказе попробуй ещё раз до конца брони. Чтобы проверить истечение, забронируй другое место и дождись окончания таймера.</p>
            </details>
          </aside>
        </div>
      )}
    </main>
  );
}
