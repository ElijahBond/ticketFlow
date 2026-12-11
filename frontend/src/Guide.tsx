import { accountLink } from './ui';

const steps = [
  {
    label: 'Войди как артист',
    detail: 'На странице входа в карточке «Артист» нажми «Заполнить вход», затем «Войти». Откроется кабинет.',
    href: accountLink('/artist', 'artist'),
    action: 'Вход артиста',
  },
  {
    label: 'Опубликуй событие',
    detail: 'В кабинете укажи название, будущую дату, цену в целых рублях и несколько мест. Например, создай событие «Вечер живой музыки» на 12 мест.',
    href: '/artist',
    action: 'Кабинет артиста',
  },
  {
    label: 'Войди как покупатель',
    detail: 'Открой приватное окно и войди через карточку «Покупатель». В афише найди событие и открой страницу с местами.',
    href: accountLink('/#afisha', 'buyer'),
    action: 'Вход покупателя',
  },
  {
    label: 'Забронируй свободное место',
    detail: 'Нажми на номер свободного места, затем «Забронировать». Откроется страница оплаты с таймером на 10 минут.',
    href: '/#afisha',
    action: 'Открыть афишу',
  },
  {
    label: 'Дождись результата оплаты',
    detail: 'Нажми «Оплатить» и дождись итогового статуса. При успехе появится номер билета. При отказе попробуй снова, пока действует бронь. Результат выбирает симулятор.',
  },
];

export function Guide() {
  return (
    <main className="shell inner-page guide-page" id="main">
      <a className="back-link" href="/#afisha">← К афише</a>
      <div className="page-heading">
        <p className="eyebrow">ДЕМОНСТРАЦИЯ TICKETFLOW</p>
        <h1>Как проверить TicketFlow</h1>
        <p>Пройди путь от публикации события до получения билета.</p>
      </div>
      <div className="two-column guide-layout">
        <section className="panel surface" aria-labelledby="scenario-title">
          <h2 id="scenario-title">От события до билета</h2>
          <ol className="guide-steps">
            {steps.map((step, index) => (
              <li key={step.label}>
                <span aria-hidden="true" className="step-count">{index + 1}</span>
                <div>
                  <h3>{step.label}</h3>
                  <p>{step.detail}</p>
                  {step.href && <a className="text-link" href={step.href}>{step.action} <span aria-hidden="true">↗</span></a>}
                </div>
              </li>
            ))}
          </ol>
        </section>
        <aside className="panel surface guide-cases" aria-label="Дополнительные проверки">
          <h2>Ещё три проверки</h2>
          <details open>
            <summary>Два окна, одно место</summary>
            <p>Войди как покупатель в обычном и приватном окне. Можно использовать готовый аккаунт в обоих. Заранее выбери одно место и по очереди нажми «Забронировать». В первом окне появится таймер, во втором — сообщение, что место занято.</p>
          </details>
          <details>
            <summary>Срок брони истёк</summary>
            <p>На другом месте создай бронь и оставь страницу открытой на 10 минут. Когда таймер закончится, выбери место заново. Исход уже начатой оплаты можно дождаться и после окончания таймера.</p>
          </details>
          <details>
            <summary>Оплата отклонена</summary>
            <p>Если первая оплата прошла, забронируй ещё одно место и начни новую оплату. Симулятор чередует исходы по ID попытки. При отказе билет не появится, а в пределах времени брони доступна новая попытка.</p>
          </details>
          <div className="guide-note">
            <h3>Платёж занимает дольше?</h3>
            <p>Оставь вкладку открытой. Пока идёт проверка, результат обновляется автоматически.</p>
          </div>
        </aside>
      </div>
    </main>
  );
}
