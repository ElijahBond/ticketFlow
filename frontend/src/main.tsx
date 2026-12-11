import { createRoot } from 'react-dom/client';
import { Account } from './Account';
import { Artist } from './Artist';
import { Catalog } from './Catalog';
import { Checkout, type CheckoutStatus } from './Checkout';
import { EventDetails } from './EventDetails';
import { Guide } from './Guide';
import { api, useQuery, type Member } from './api';
import { Empty, Footer, Header } from './ui';
import './styles.css';

function readStatus(bookingID: number, signal: AbortSignal) {
  return api<CheckoutStatus>(`/bookings/${bookingID}/payment-status`, { signal });
}

function App() {
  const session = useQuery<Member>('/me');
  const path = location.pathname.replace(/\/+$/, '') || '/';
  const event = /^\/events\/([1-9]\d*)$/.exec(path);
  const checkout = /^\/checkout\/([1-9]\d*)$/.exec(path);
  const sessionUnavailable = !!session.error && session.error.status !== 401;

  let page;
  if (path === '/') {
    page = <Catalog member={session.data} />;
  } else if (path === '/account') {
    page = <Account member={session.data} />;
  } else if (path === '/artist') {
    page = <Artist member={session.data} loading={session.loading} sessionUnavailable={sessionUnavailable} />;
  } else if (path === '/guide') {
    page = <Guide />;
  } else if (event) {
    page = <EventDetails eventID={Number(event[1])} member={session.data} sessionLoading={session.loading} sessionUnavailable={sessionUnavailable} />;
  } else if (checkout) {
    page = <Checkout bookingID={Number(checkout[1])} readStatus={readStatus} />;
  } else {
    page = <main className="shell inner-page" id="main"><Empty title="Страница не найдена"><a href="/#afisha">Открыть афишу</a></Empty></main>;
  }

  return (
    <>
      <a className="skip-link" href="#main">К содержанию</a>
      <Header member={session.data} loading={session.loading} />
      {page}
      <Footer />
    </>
  );
}

createRoot(document.getElementById('root')!).render(<App />);
