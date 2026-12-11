import { useRef, useState, type FormEvent } from 'react';
import { api, ApiError, errorText, useQuery, type Member, type Role } from './api';
import { Notice } from './ui';

interface DemoAccount {
  email: string;
  password: string;
  role: Role;
}

const demoRoles = {
  artist: { title: 'Артист', genitive: 'артиста' },
  buyer: { title: 'Покупатель', genitive: 'покупателя' },
};

const demoFields = [
  { key: 'email', title: 'Почта', action: 'Скопировать почту', copied: 'Почта скопирована.' },
  { key: 'password', title: 'Пароль', action: 'Скопировать пароль', copied: 'Пароль скопирован.' },
] as const;

function destination(next: string | null, role: Role) {
  if (next) {
    try {
      const url = new URL(next, location.origin);
      if (url.origin === location.origin && url.pathname !== '/account') {
        return url.href;
      }
    } catch {
      // Use the member's default page if the return URL is invalid.
    }
  }
  return role === 'artist' ? '/artist' : '/#afisha';
}

export function Account({ member }: { member?: Member }) {
  const params = new URLSearchParams(location.search);
  const [mode, setMode] = useState(params.get('mode') === 'register' ? 'register' : 'login');
  const [role, setRole] = useState<Role>(params.get('role') === 'artist' ? 'artist' : 'buyer');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const submitButton = useRef<HTMLButtonElement>(null);
  const registering = mode === 'register';

  function changeMode(next: 'login' | 'register') {
    if (mode === next) return;
    setMode(next);
    setPassword('');
    setError('');
  }

  function fillDemo(account: DemoAccount) {
    setMode('login');
    setEmail(account.email);
    setPassword(account.password);
    setError('');
    requestAnimationFrame(() => submitButton.current?.focus());
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const credentials = { email: email.trim(), password: String(form.get('password')) };
    let registered = false;
    setBusy(true);
    setError('');
    try {
      if (registering) {
        await api('/register', {
          method: 'POST',
          json: { ...credentials, display_name: String(form.get('name')).trim(), role },
        });
        registered = true;
      }
      await api('/login', { method: 'POST', json: credentials });
      let session: Member;
      try {
        session = await api<Member>('/me');
      } catch (failure) {
        if (failure instanceof ApiError && failure.status === 401) {
          if (registered) changeMode('login');
          setError('Браузер не сохранил сессию. Открой сайт по адресу localhost в Chrome или Firefox и войди снова.');
          return;
        }
        throw failure;
      }
      location.assign(destination(params.get('next'), session.role));
    } catch (failure) {
      if (registered) {
        changeMode('login');
        setError('Аккаунт создан. Сейчас не удалось войти автоматически. Попробуй войти с той же почтой и паролем.');
      } else if (failure instanceof ApiError && failure.status === 409 && registering) {
        setError('Эта почта уже зарегистрирована. Войди с этой почтой или укажи другую.');
      } else if (failure instanceof ApiError && failure.status === 401 && !registering) {
        setError('Неверная почта или пароль. Проверь данные и попробуй снова.');
      } else {
        setError(errorText(failure, 'Проверь поля формы и попробуй снова.'));
      }
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="shell inner-page" id="main">
      <a className="back-link" href="/#afisha">← К афише</a>
      <div className="auth-layout">
        <aside className="auth-art">
          <div>
            <p className="eyebrow">АККАУНТ TICKETFLOW</p>
            <h1>Встречаемся<br />на событии.</h1>
            <p>Покупатели бронируют места. Артисты публикуют свои события и открывают продажу билетов.</p>
          </div>
        </aside>
        <section className="panel auth-panel" aria-labelledby="account-title">
          <div className="segmented" aria-label="Действие с аккаунтом">
            <button type="button" aria-pressed={!registering} disabled={busy} onClick={() => changeMode('login')}>Вход</button>
            <button type="button" aria-pressed={registering} disabled={busy} onClick={() => changeMode('register')}>Регистрация</button>
          </div>
          <h2 id="account-title">{registering ? 'Создать аккаунт' : member ? 'Сменить аккаунт' : 'Войти в TicketFlow'}</h2>
          <p className="muted">{registering ? 'Выбери роль для нового аккаунта.' : 'Введи почту и пароль.'}</p>
          <DemoAccounts disabled={busy} onFill={fillDemo} />
          <form onSubmit={submit} className="form">
            {registering && (
              <>
                <fieldset disabled={busy} className="role-picker">
                  <legend className="sr-only">Роль аккаунта</legend>
                  <label><input type="radio" name="role" checked={role === 'buyer'} onChange={() => setRole('buyer')} /><span>Покупатель</span></label>
                  <label><input type="radio" name="role" checked={role === 'artist'} onChange={() => setRole('artist')} /><span>Артист</span></label>
                </fieldset>
                <label>Имя<input name="name" autoComplete="name" placeholder="Например, Анна" required disabled={busy} /></label>
              </>
            )}
            <label>Электронная почта<input type="email" name="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="name@example.com" required disabled={busy} /></label>
            <label>Пароль<input key={mode} type="password" name="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete={registering ? 'new-password' : 'current-password'} required disabled={busy} /></label>
            {error && <Notice kind="error">{error}</Notice>}
            <button ref={submitButton} type="submit" className="button button-dark button-wide" disabled={busy}>
              {busy ? 'Подождите…' : registering ? 'Создать аккаунт и войти' : 'Войти'} <span aria-hidden="true">→</span>
            </button>
          </form>
          <p className="field-note">
            {registering ? 'Для проверки регистрации укажи новый адрес.' : 'Для проверки конкуренции войди как покупатель в обычном и приватном окне.'}
            {' '}<a href="/guide">Все шаги проверки</a>
          </p>
        </section>
      </div>
    </main>
  );
}

function DemoAccounts({ disabled, onFill }: {
  disabled: boolean;
  onFill: (account: DemoAccount) => void;
}) {
  const { data: accounts } = useQuery<DemoAccount[]>('/demo-accounts');
  const [message, setMessage] = useState('');
  if (!accounts?.length) return null;

  async function copy(value: string, success: string) {
    try {
      await navigator.clipboard.writeText(value);
      setMessage(success);
    } catch {
      setMessage('Выдели нужное значение и скопируй вручную.');
    }
  }

  return (
    <section className="demo-access" aria-labelledby="demo-access-title">
      <h3 id="demo-access-title">Войти без регистрации</h3>
      <p>Скопируй данные или заполни форму одним нажатием.</p>
      <div className="demo-grid">
        {accounts.map((account) => {
          const role = demoRoles[account.role];
          return (
            <article key={account.role} className="demo-account">
              <h4>{role.title}</h4>
              <dl className="demo-values">
                {demoFields.map((field) => (
                  <div key={field.key}>
                    <dt>{field.title}</dt>
                    <dd>
                      <code>{account[field.key]}</code>
                      <button
                        type="button"
                        className="copy-value"
                        aria-label={field.action + ' ' + role.genitive}
                        title={field.action}
                        onClick={() => void copy(account[field.key], field.copied)}
                      >
                        <span className="copy-icon" aria-hidden="true" />
                      </button>
                    </dd>
                  </div>
                ))}
              </dl>
              <button
                type="button"
                className="button button-outline button-wide demo-fill"
                aria-label={'Заполнить вход для ' + role.genitive}
                disabled={disabled}
                onClick={() => { setMessage(''); onFill(account); }}
              >
                Заполнить вход <span aria-hidden="true">↓</span>
              </button>
            </article>
          );
        })}
      </div>
      <p className="demo-message" role="status">{message}</p>
    </section>
  );
}
