const app = document.getElementById('app');
const state = { token: localStorage.getItem('ssubench_token'), user: null, route: '', tab: 'all', page: 0, toastTimer: null };
const statusNames = { draft: 'Черновик', published: 'Сбор откликов', in_progress: 'В работе', awaiting_confirmation: 'Ждёт подтверждения', paid: 'Оплачено', cancelled: 'Отменено' };
const bidNames = { pending: 'На рассмотрении', accepted: 'Принят', rejected: 'Отклонён' };
const formatPoints = n => new Intl.NumberFormat('ru-RU').format(Number(n || 0));
const formatDate = s => new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short', year: 'numeric' }).format(new Date(s));
const shortID = s => String(s || '').slice(0, 8);
const escapeHTML = value => String(value ?? '').replace(/[&<>"']/g, ch => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[ch]);
const logo = `<a class="logo" href="#/tasks" aria-label="SSUbench — задания"><span class="logo-mark" aria-hidden="true"><i></i><i></i><i></i><i></i></span><span class="logo-text">SSUbench</span></a>`;

async function api(path, options = {}) {
  const headers = { 'Content-Type': 'application/json', ...(state.token ? { Authorization: `Bearer ${state.token}` } : {}), ...(options.headers || {}) };
  let response;
  try { response = await fetch(path, { ...options, headers }); }
  catch { throw new Error('Не удалось связаться с сервером. Проверьте соединение и попробуйте снова.'); }
  let payload;
  try { payload = await response.json(); } catch { payload = {}; }
  if (response.status === 401 && !path.startsWith('/auth/')) {
    localStorage.removeItem('ssubench_token'); state.token = null; state.user = null;
    location.hash = '#/login';
    throw new Error('Сессия завершилась. Войдите снова.');
  }
  if (!response.ok) throw new Error(humanError(payload.error, response.status));
  return payload.data;
}

function humanError(message, status) {
  const known = {
    'invalid credentials': 'Неверная почта или пароль.',
    'user is blocked': 'Аккаунт заблокирован.',
    'user already exists': 'Такая почта уже зарегистрирована.',
    'forbidden': 'Это действие вам недоступно.',
    'task is not published': 'Задание уже не принимает отклики.',
    'bid already exists': 'Вы уже откликнулись на это задание.',
    'invalid task status transition': 'Статус задания изменился. Обновите страницу.',
    'insufficient balance': 'Недостаточно доступных баллов для выбора исполнителя.',
  };
  if (message?.includes('Field validation')) {
    const field = message.match(/validation for '([^']+)' failed on the '([^']+)' tag/);
    const names = { Title: 'Название задачи', Description: 'Описание', Reward: 'Награда', Note: 'Что сделано', URL: 'Ссылка на результат', DisplayName: 'Имя', Email: 'Почта', Password: 'Пароль' };
    const rules = { required: 'заполните поле', min: 'значение слишком короткое или маленькое', max: 'значение слишком длинное', email: 'укажите корректный адрес', http_url: 'укажите ссылку с http:// или https://' };
    return field ? `${names[field[1]] || 'Поле'}: ${rules[field[2]] || 'проверьте значение'}.` : 'Проверьте заполнение полей и попробуйте снова.';
  }
  return known[message] || (status >= 500 ? 'Ошибка сервера. Попробуйте позже.' : message || 'Не удалось выполнить действие.');
}

function toast(message) {
  document.querySelector('.toast')?.remove();
  const el = document.createElement('div'); el.className = 'toast'; el.setAttribute('role', 'status'); el.textContent = message;
  document.body.append(el); clearTimeout(state.toastTimer); state.toastTimer = setTimeout(() => el.remove(), 4800);
}

function chip(status, bid = false) {
  const name = (bid ? bidNames : statusNames)[status] || status;
  return `<span class="chip ${escapeHTML(status)}"><span class="dot" aria-hidden="true"></span>${escapeHTML(name)}</span>`;
}

function navItem(route, icon, label, active) {
  return `<a href="#/${route}" class="${active === route ? 'active' : ''}"><span class="nav-icon" aria-hidden="true">${icon}</span><span class="nav-label">${label}</span></a>`;
}

function shell(active, title, content) {
  const initials = escapeHTML((state.user?.display_name || state.user?.email || 'S').slice(0, 1).toUpperCase());
  const isCustomer = state.user?.role === 'customer';
  const nav = [navItem('tasks', '▦', 'Задания', active), navItem('my', '◫', 'Моя работа', active), navItem('points', '◉', 'Баллы', active), ...(state.user?.role === 'admin' ? [navItem('admin', '♙', 'Пользователи', active)] : [])].join('');
  app.innerHTML = `<div class="shell"><aside class="sidebar">${logo}<div class="nav-caption">Рабочее пространство</div><nav class="nav" aria-label="Основное меню">${nav}</nav><div class="sidebar-bottom"><div class="account-name"><a href="#/profile">${escapeHTML(state.user?.display_name || state.user?.email)}</a></div><div class="role">${isCustomer ? 'Заказчик' : state.user?.role === 'executor' ? 'Исполнитель' : 'Администратор'}</div><button class="text-button" data-action="logout">Выйти из аккаунта</button></div></aside><div class="main-wrap"><header class="topbar"><span class="topbar-title">${escapeHTML(title)}</span><div class="topbar-right"><a class="balance-pill" href="#/points" aria-label="Доступно: ${formatPoints((state.user?.balance || 0) - (state.user?.reserved_balance || 0))} баллов"><span class="coin" aria-hidden="true">●</span>${formatPoints((state.user?.balance || 0) - (state.user?.reserved_balance || 0))} доступно</a><a class="avatar" href="#/profile" aria-label="Открыть профиль">${initials}</a></div></header><main class="page">${content}</main></div></div><nav class="mobile-nav" aria-label="Мобильное меню">${navItem('tasks','▦','Задания',active)}${navItem('my','◫','Моя работа',active)}${navItem('points','◉','Баллы',active)}</nav>`;
}

function pageHead(title, description = '', action = '') {
  return `<div class="page-head"><div><div class="eyebrow">SSUbench / Рабочее пространство</div><h1>${title}</h1>${description ? `<p>${description}</p>` : ''}</div>${action}</div>`;
}

function empty(title, text, action = '') {
  return `<div class="card empty"><div class="empty-icon" aria-hidden="true">▦</div><h2>${title}</h2><p>${text}</p>${action}</div>`;
}

function taskCard(task, extra = '') {
  const description = String(task.description || '').replace(/\s+/g, ' ').slice(0, 155);
  return `<a class="card task-card" href="#/task/${escapeHTML(task.id)}"><div class="task-card-top">${chip(task.status)}<span class="small muted">${formatDate(task.created_at)}</span></div><h2>${escapeHTML(task.title)}</h2><p>${escapeHTML(description)}${description.length >= 155 ? '…' : ''}</p><div class="task-card-bottom"><span class="reward"><strong>${formatPoints(task.reward)}</strong> баллов</span><span class="small link">${extra || 'Открыть задание →'}</span></div></a>`;
}

function authPage(mode) {
  const register = mode === 'register';
  app.innerHTML = `<div class="auth-page"><section class="auth-brand">${logo}<div class="auth-copy"><div class="eyebrow">Задания и навыки</div><h1>Хорошая работа начинается с ясной задачи.</h1><p>Публикуйте задания, находите исполнителей и обменивайтесь баллами за результат.</p><div class="auth-steps"><div class="auth-step"><b>01</b> Опишите задачу и награду</div><div class="auth-step"><b>02</b> Выберите отклик</div><div class="auth-step"><b>03</b> Подтвердите результат</div></div></div><div class="auth-foot">Баллы действуют только внутри SSUbench и не являются деньгами.</div></section><section class="auth-panel"><div class="auth-box"><div class="auth-tabs"><a href="#/login" class="${!register ? 'active' : ''}">Вход</a><a href="#/register" class="${register ? 'active' : ''}">Регистрация</a></div><h2>${register ? 'Создать аккаунт' : 'С возвращением'}</h2><p>${register ? 'Выберите роль и начните работу с заданиями.' : 'Войдите, чтобы продолжить работу.'}</p><form id="auth-form">${register ? `<div class="field"><label for="display-name">Имя</label><input id="display-name" name="display_name" autocomplete="name" maxlength="80" required placeholder="Как к вам обращаться"></div>` : ''}<div class="field"><label for="email">Электронная почта</label><input id="email" name="email" type="email" autocomplete="email" required placeholder="you@example.com"></div><div class="field"><label for="password">Пароль</label><input id="password" name="password" type="password" autocomplete="${register ? 'new-password' : 'current-password'}" minlength="${register ? '6' : '1'}" required placeholder="Не менее 6 символов"></div>${register ? `<div class="field"><label>Как будете пользоваться?</label><div class="role-select"><label class="role-option"><input type="radio" name="role" value="customer" checked><strong>Заказчик</strong><span>Создаю задания и выбираю исполнителя</span></label><label class="role-option"><input type="radio" name="role" value="executor"><strong>Исполнитель</strong><span>Ищу задачи и выполняю работу</span></label></div></div>` : ''}<div id="form-error" aria-live="polite"></div><button class="button primary full" type="submit">${register ? 'Создать аккаунт' : 'Войти'}</button></form><p class="small muted" style="margin-top:19px">Новый аккаунт получает 1 000 демонстрационных баллов.</p></div></section></div>`;
}

async function loadProfile() {
  if (!state.token) return false;
  try { state.user = await api('/users/me'); return true; }
  catch (error) { if (state.token) toast(error.message); return false; }
}

async function renderTasks() {
  shell('tasks', 'Задания', `<div class="loading">Загружаем задания…</div>`);
  const tasks = await api(`/tasks?status=published&limit=20&offset=${state.page * 20}`);
  const published = tasks;
  const visible = state.user.role === 'customer' ? published.filter(task => task.customer_id !== state.user.id) : published;
  const action = state.user.role === 'customer' ? `<a class="button primary" href="#/new">＋ Создать задание</a>` : '';
  const content = `${pageHead('Открытые задания', 'Задания, которые сейчас принимают отклики.', action)}<div class="columns"><section>${visible.length ? `<div class="list">${visible.map(task => taskCard(task)).join('')}</div>` : empty('Открытых заданий пока нет', state.user.role === 'customer' ? 'Создайте задание, чтобы найти исполнителя.' : 'Загляните сюда позже — новые задачи появятся после публикации.', action)}${pager(tasks.length)}</section><aside class="rail"><div class="card rail-card"><div class="eyebrow">Как это работает</div><h2>${state.user.role === 'customer' ? 'От идеи до результата' : 'Найдите задачу по силам'}</h2><p>${state.user.role === 'customer' ? 'Опишите задачу, опубликуйте её и выберите отклик. Награда резервируется при выборе исполнителя и переводится после подтверждения.' : 'Прочитайте описание, расскажите в отклике, как выполните работу, и дождитесь решения заказчика.'}</p><a class="link small" href="#/my">Перейти к моей работе →</a></div></aside></div>`;
  shell('tasks', 'Задания', content);
}

async function renderMy() {
  shell('my', 'Моя работа', `<div class="loading">Загружаем вашу работу…</div>`);
  const isCustomer = state.user.role === 'customer';
  const tabs = isCustomer ? [['all','Все'],['attention','Требуют внимания'],['published','Опубликованы'],['in_progress','В работе'],['done','Завершены']] : [['all','Все'],['pending','Отклики'],['in_progress','В работе'],['awaiting_confirmation','Ожидают'],['paid','Оплачено']];
  const current = tabs.some(([key]) => key === state.tab) ? state.tab : 'all';
  const [all, counts] = await Promise.all([
    api(`/tasks/mine?view=${current}&limit=20&offset=${state.page * 20}`),
    api('/tasks/mine/summary'),
  ]);
  const tabHTML = `<div class="tabs" role="tablist" aria-label="Статус работы">${tabs.map(([key,label]) => `<button class="tab ${current === key ? 'active' : ''}" type="button" data-action="tab" data-tab="${key}" role="tab" aria-selected="${current === key}">${label} <span class="tab-count">${counts[key] ?? 0}</span></button>`).join('')}</div>`;
  const hint = isCustomer ? 'Здесь собраны все ваши задания и действия, которые ждут решения.' : 'Отклики и назначенные задачи в одном месте.';
  const action = isCustomer ? `<a class="button primary" href="#/new">＋ Создать задание</a>` : `<a class="button secondary" href="#/tasks">Найти задания</a>`;
  shell('my', 'Моя работа', `${pageHead('Моя работа', hint, action)}<div class="overview-grid"><div class="card metric"><div class="label">Всего заданий</div><div class="value">${counts.all ?? 0}</div></div><div class="card metric"><div class="label">Требуют внимания</div><div class="value">${counts.attention ?? 0}</div></div><div class="card metric"><div class="label">Баланс</div><div class="value">${formatPoints(state.user.balance - state.user.reserved_balance)}</div></div></div>${tabHTML}${all.length ? `<div class="list">${all.map(task => taskCard(task, !isCustomer && task.my_bid_status ? escapeHTML(bidNames[task.my_bid_status] || '') : '')).join('')}</div>` : empty('Здесь пока пусто', isCustomer ? 'Начните с нового задания или откройте другую вкладку.' : 'Найдите интересную задачу и оставьте отклик.', action)}${pager(all.length, counts[current])}`);
}

function pager(count, total = null) {
  return `<div class="form-actions" style="margin-top:20px">${state.page > 0 ? `<button class="button secondary" data-action="previous-page">← Назад</button>` : ''}${(total === null ? count === 20 : (state.page + 1) * 20 < total) ? `<button class="button secondary" data-action="next-page">Далее →</button>` : ''}</div>`;
}

function timeline(status) {
  const steps = [['draft','Создано'],['published','Опубликовано'],['in_progress','Исполнитель выбран'],['awaiting_confirmation','Работа готова'],['paid','Баллы переведены']];
  const order = steps.map(item => item[0]);
  const current = status === 'cancelled' ? 0 : order.indexOf(status);
  return `<div class="timeline">${steps.map(([key,label],index) => `<div class="timeline-row ${index <= current ? 'done' : ''}"><span class="timeline-node" aria-hidden="true">${index <= current ? '✓' : ''}</span>${label}</div>`).join('')}</div>`;
}

async function renderTask(id) {
  shell('tasks', 'Задание', `<div class="loading">Открываем задание…</div>`);
  const task = await api(`/tasks/${encodeURIComponent(id)}`);
  const isOwner = task.customer_id === state.user.id;
  const isExecutor = state.user.role === 'executor';
  const bids = await api(`/tasks/${encodeURIComponent(id)}/bids`);
  const ownBid = bids.find(bid => bid.executor_id === state.user.id);
  const action = [];
  if (isOwner && task.status === 'draft') action.push(`<a class="button secondary full" href="#/edit/${escapeHTML(id)}">Редактировать черновик</a><button class="button primary full" data-action="publish" data-id="${escapeHTML(id)}">Опубликовать задание</button><button class="button danger full" data-action="cancel" data-id="${escapeHTML(id)}">Отменить черновик</button>`);
  if (isOwner && task.status === 'published') action.push(`<p>Просмотрите отклики ниже и выберите исполнителя. После выбора новые отклики не принимаются.</p><button class="button danger full" data-action="cancel" data-id="${escapeHTML(id)}">Отменить задание</button>`);
  if (isOwner && task.status === 'awaiting_confirmation') action.push(`<div class="notice warn">Подтверждение переведёт исполнителю ${formatPoints(task.reward)} баллов. Ваш баланс после перевода: ${formatPoints(state.user.balance - task.reward)}.</div><button class="button primary full" data-action="confirm" data-id="${escapeHTML(id)}" >Подтвердить и перевести баллы</button>`);
  if (isExecutor && task.status === 'published' && !ownBid) action.push(`<h2>Откликнуться</h2><p>Коротко расскажите, как выполните задачу.</p><form id="bid-form" data-id="${escapeHTML(id)}"><div class="field"><label for="bid-comment">Ваш отклик</label><textarea id="bid-comment" name="comment" maxlength="1000" required placeholder="Опишите подход и сроки…" style="min-height:110px"></textarea></div><div id="form-error" aria-live="polite"></div><button class="button primary full" type="submit">Отправить отклик</button></form>`);
  if (isExecutor && task.status === 'published' && ownBid) action.push(`<div class="notice info">Ваш отклик отправлен. Ожидайте решения заказчика.</div>`);
  if (isExecutor && task.status === 'in_progress' && task.executor_id === state.user.id) action.push(`<h2>Сдать работу</h2><p>Опишите результат. При необходимости добавьте ссылку на готовую работу.</p><form id="submission-form" data-id="${escapeHTML(id)}"><div class="field"><label for="submission-note">Что сделано</label><textarea id="submission-note" name="note" required minlength="10" maxlength="2000" placeholder="Опишите выполненную работу…"></textarea></div><div class="field"><label for="submission-url">Ссылка на результат (необязательно)</label><input id="submission-url" name="url" type="url" maxlength="2048" placeholder="https://…"></div><div id="form-error" aria-live="polite"></div><button class="button primary full" type="submit">Передать результат заказчику</button></form>`);
  if (!action.length) action.push(`<p>${task.status === 'paid' ? 'Задание завершено, баллы переведены.' : task.status === 'cancelled' ? 'Задание отменено.' : task.status === 'awaiting_confirmation' ? 'Ожидаем подтверждения заказчика.' : task.status === 'in_progress' ? 'Исполнитель работает над заданием.' : 'Сейчас доступно только чтение.'}</p>`);
  const bidSection = isOwner && bids.length ? `<div class="section-title"><h2>Отклики <span class="muted">${bids.length}</span></h2></div>${bids.map(bid => `<div class="card bid-card"><div class="bid-card-head"><div class="bid-person"><span class="avatar">${escapeHTML((bid.executor_name || shortID(bid.executor_id)).slice(0,2).toUpperCase())}</span>${escapeHTML(bid.executor_name || shortID(bid.executor_id))}</div>${chip(bid.status,true)}</div><p>${escapeHTML(bid.comment || 'Без комментария')}</p>${task.status === 'published' && bid.status === 'pending' ? `<button class="button secondary" data-action="accept" data-id="${escapeHTML(id)}" data-bid="${escapeHTML(bid.id)}">Выбрать исполнителя</button>` : ''}</div>`).join('')}` : isOwner && task.status === 'published' ? `<div class="section-title"><h2>Отклики</h2></div>${empty('Откликов пока нет','Когда исполнитель откликнется, его предложение появится здесь.')}` : '';
  const ownBidSection = isExecutor && ownBid ? `<div class="section-title"><h2>Ваш отклик</h2></div><div class="card bid-card">${chip(ownBid.status,true)}<p>${escapeHTML(ownBid.comment || 'Без комментария')}</p></div>` : '';
  const submission = task.submission_note ? `<div class="divider"></div><h2>Результат работы</h2><div class="detail-description">${escapeHTML(task.submission_note)}</div>${task.submission_url ? `<p><a class="link" href="${escapeHTML(task.submission_url)}" target="_blank" rel="noopener noreferrer">Открыть результат ↗</a></p>` : ''}` : '';
  shell('tasks', 'Задание', `<div style="margin-bottom:20px"><a class="link small" href="#/tasks">← К заданиям</a></div><div class="columns"><div><article class="card detail-main">${chip(task.status)}<h1>${escapeHTML(task.title)}</h1><div class="detail-meta"><span>Создано ${formatDate(task.created_at)}</span><span>Заказчик ${escapeHTML(task.customer_name || shortID(task.customer_id))}</span>${task.executor_id ? `<span>Исполнитель ${escapeHTML(task.executor_name || shortID(task.executor_id))}</span>` : ''}</div><div class="divider"></div><h2>О задаче</h2><div class="detail-description">${escapeHTML(task.description)}</div><div class="divider"></div>${submission}<h2>Ход работы</h2>${timeline(task.status)}</article>${bidSection}${ownBidSection}</div><aside class="rail"><div class="card rail-card"><div class="eyebrow">Награда за задачу</div><span class="reward"><strong>${formatPoints(task.reward)}</strong> баллов</span><h2>Следующий шаг</h2>${action.join('')}</div></aside></div>`);
}

function renderProfile() {
  shell('profile', 'Профиль', `${pageHead('Профиль', 'Ваше имя видно заказчикам и исполнителям.')}<div class="card form-card"><form id="profile-form"><div class="field"><label for="profile-name">Имя</label><input id="profile-name" name="display_name" required maxlength="80" value="${escapeHTML(state.user.display_name)}"></div><p class="small muted">${escapeHTML(state.user.email)}</p><div id="form-error" aria-live="polite"></div><button class="button primary" type="submit">Сохранить</button></form></div>`);
}

function taskForm(task = null) {
  const editing = Boolean(task);
  const title = editing ? 'Редактировать черновик' : 'Новое задание';
  shell('my', title, `${pageHead(title, editing ? 'Изменения сохранятся в черновике. После публикации редактирование будет закрыто.' : 'Опишите результат, который ожидаете получить. Задание сначала сохранится как черновик.')}<div class="card form-card"><form id="task-form" ${editing ? `data-id="${escapeHTML(task.id)}"` : ''}><div class="field"><label for="title">Название задачи</label><input id="title" name="title" required minlength="3" maxlength="255" placeholder="Например: оформить презентацию" value="${escapeHTML(task?.title || '')}"><span class="help">Кратко обозначьте конечный результат.</span></div><div class="field"><label for="description">Описание</label><textarea id="description" name="description" required minlength="10" placeholder="Что нужно сделать? Какие материалы и требования важны?">${escapeHTML(task?.description || '')}</textarea><span class="help">Не менее 10 символов. Опишите ожидаемый результат и детали.</span></div><div class="field"><label for="reward">Награда, баллов</label><input id="reward" name="reward" type="number" min="1" step="1" required placeholder="300" value="${editing ? Number(task.reward) : ''}"><span class="help">Доступно ${formatPoints(state.user.balance - state.user.reserved_balance)} баллов. Награда резервируется при выборе исполнителя.</span></div><div id="form-error" aria-live="polite"></div><div class="form-actions"><button class="button primary" type="submit">${editing ? 'Сохранить изменения' : 'Сохранить черновик'}</button><a class="button secondary" href="${editing ? `#/task/${escapeHTML(task.id)}` : '#/my'}">Отмена</a></div></form></div>`);
}

function renderNew() {
  if (state.user.role !== 'customer') { location.hash = '#/tasks'; return; }
  taskForm();
}

async function renderEdit(id) {
  const task = await api(`/tasks/${encodeURIComponent(id)}`);
  if (task.customer_id !== state.user.id || task.status !== 'draft') { location.hash = `#/task/${encodeURIComponent(id)}`; return; }
  taskForm(task);
}

async function renderPoints() {
  shell('points', 'Баллы', `<div class="loading">Загружаем историю…</div>`);
  const payments = await api(`/payments?limit=20&offset=${state.page * 20}`);
  const rows = payments.map(payment => { const incoming = payment.to_user_id === state.user.id; return `<div class="transaction"><div><div class="transaction-title"><a href="#/task/${escapeHTML(payment.task_id)}">Задание ${escapeHTML(shortID(payment.task_id))} →</a></div><div class="transaction-sub">${formatDate(payment.created_at)} · ${incoming ? 'Получено за работу' : 'Оплата исполнителю'}</div></div><span class="amount ${incoming ? 'plus' : 'minus'}">${incoming ? '+' : '−'}${formatPoints(payment.amount)} баллов</span></div>`; }).join('');
  shell('points', 'Баллы', `${pageHead('Мои баллы','История переводов за выполненные задания.')}<div class="columns"><section><div class="card" style="padding:28px;margin-bottom:22px"><div class="eyebrow">Баланс баллов</div><div style="font-size:2.6rem;font-weight:800;letter-spacing:-.06em;margin:8px 0">${formatPoints(state.user.balance)} <span style="font-size:1.1rem;letter-spacing:0">баллов</span></div><p class="small" style="margin:0 0 10px">Доступно: <strong>${formatPoints(state.user.balance - state.user.reserved_balance)}</strong> · Зарезервировано: <strong>${formatPoints(state.user.reserved_balance)}</strong></p><p class="small muted" style="margin:0">Баллы действуют только внутри SSUbench и не являются деньгами.</p></div><h2>История переводов</h2>${payments.length ? `<div class="card">${rows}</div>` : empty('Переводов пока нет','Когда работа будет принята и оплачена, операция появится здесь.')}${pager(payments.length)}</section><aside class="rail"><div class="card rail-card"><div class="eyebrow">Как начисляются баллы</div><h2>За полезную работу</h2><p>Новые аккаунты получают стартовые баллы. После подтверждения выполненного задания награда переходит от заказчика исполнителю.</p></div></aside></div>`);
}

async function renderAdmin() {
  if (state.user.role !== 'admin') { location.hash = '#/tasks'; return; }
  shell('admin', 'Пользователи', `<div class="loading">Загружаем пользователей…</div>`);
  const users = await api(`/users?limit=20&offset=${state.page * 20}`);
  shell('admin', 'Пользователи', `${pageHead('Пользователи','Управление доступом к сервису.')}<div class="list">${users.map(user => `<div class="card transaction"><div><div class="transaction-title">${escapeHTML(user.email)}</div><div class="transaction-sub">${escapeHTML(user.role)} · ${user.is_blocked ? 'Заблокирован' : 'Активен'}</div></div><button class="button ${user.is_blocked ? 'secondary' : 'danger'}" data-action="${user.is_blocked ? 'unblock' : 'block'}" data-id="${escapeHTML(user.id)}">${user.is_blocked ? 'Разблокировать' : 'Заблокировать'}</button></div>`).join('')}</div>${pager(users.length)}`);
}

async function render() {
  const route = location.hash.replace(/^#\/?/, '') || (state.token ? 'tasks' : 'login');
  state.route = route;
  document.title = `${route.startsWith('task/') ? 'Задание' : route.startsWith('edit/') ? 'Редактировать черновик' : route === 'my' ? 'Моя работа' : route === 'points' ? 'Баллы' : route === 'new' ? 'Новое задание' : 'SSUbench'} — SSUbench`;
  if (!state.token) { authPage(route === 'register' ? 'register' : 'login'); return; }
  if (!state.user && !(await loadProfile())) { authPage('login'); return; }
  try {
    if (route === 'tasks' || route === 'login' || route === 'register') await renderTasks();
    else if (route === 'my') await renderMy();
    else if (route === 'new') renderNew();
    else if (route.startsWith('edit/')) await renderEdit(route.slice(5));
    else if (route === 'points') await renderPoints();
    else if (route === 'profile') renderProfile();
    else if (route === 'admin') await renderAdmin();
    else if (route.startsWith('task/')) await renderTask(route.slice(5));
    else location.hash = '#/tasks';
  } catch (error) { if (state.token) shell('tasks', 'Ошибка', empty('Не удалось открыть страницу', escapeHTML(error.message), `<button class="button secondary" data-action="retry">Повторить</button>`)); }
}

window.addEventListener('hashchange', () => { state.tab = 'all'; state.page = 0; render(); });
document.addEventListener('submit', async event => {
  const form = event.target;
  if (!['auth-form','task-form','bid-form','submission-form','profile-form'].includes(form.id)) return;
  event.preventDefault();
  const button = form.querySelector('button[type="submit"]'); const errorBox = form.querySelector('#form-error');
  button.disabled = true; errorBox.innerHTML = '';
  try {
    const values = Object.fromEntries(new FormData(form));
    if (form.id === 'auth-form') {
      const register = state.route === 'register';
      const data = await api(register ? '/auth/register' : '/auth/login', { method: 'POST', body: JSON.stringify(register ? values : { email: values.email, password: values.password }) });
      state.token = data.token; localStorage.setItem('ssubench_token', state.token);
      await loadProfile(); location.hash = '#/tasks'; render(); toast(register ? 'Аккаунт создан' : 'Вы вошли в аккаунт');
    } else if (form.id === 'task-form') {
      const payload = { title: values.title.trim(), description: values.description.trim(), reward: Number(values.reward) };
      if (form.dataset.id) {
        await api(`/tasks/${form.dataset.id}`, { method: 'PATCH', body: JSON.stringify(payload) });
        location.hash = `#/task/${form.dataset.id}`; toast('Черновик обновлён');
      } else {
        const task = await api('/tasks', { method: 'POST', body: JSON.stringify(payload) });
        location.hash = `#/task/${task.id}`; toast('Черновик сохранён');
      }
    } else if (form.id === 'submission-form') {
      await api(`/tasks/${form.dataset.id}/complete`, { method: 'PATCH', body: JSON.stringify({ note: values.note.trim(), url: values.url.trim() }) });
      await renderTask(form.dataset.id); toast('Работа передана заказчику');
    } else if (form.id === 'profile-form') {
      await api('/users/me', { method: 'PATCH', body: JSON.stringify({ display_name: values.display_name.trim() }) });
      state.user = await api('/users/me');
      await renderProfile(); toast('Имя сохранено');
    } else {
      await api(`/tasks/${form.dataset.id}/bids`, { method: 'POST', body: JSON.stringify({ comment: values.comment.trim() }) });
      await renderTask(form.dataset.id); toast('Отклик отправлен');
    }
  } catch (error) { errorBox.innerHTML = `<div class="notice error">${escapeHTML(error.message)}</div>`; }
  finally { button.disabled = false; }
});

document.addEventListener('click', async event => {
  const control = event.target.closest('[data-action]'); if (!control) return;
  const action = control.dataset.action;
  if (action === 'logout') { localStorage.removeItem('ssubench_token'); state.token = null; state.user = null; location.hash = '#/login'; render(); return; }
  if (action === 'retry') { render(); return; }
  if (action === 'tab') { state.tab = control.dataset.tab; state.page = 0; renderMy(); return; }
  if (action === 'next-page' || action === 'previous-page') { state.page = Math.max(0, state.page + (action === 'next-page' ? 1 : -1)); render(); return; }
  const id = control.dataset.id;
  const confirmations = { cancel: 'Отменить задание? Это действие нельзя отменить.', accept: 'Выбрать исполнителя и зарезервировать награду? Остальные отклики будут отклонены.', confirm: 'Подтвердить работу и перевести баллы исполнителю?', block: 'Заблокировать пользователя?', unblock: 'Разблокировать пользователя?' };
  if (confirmations[action] && !window.confirm(confirmations[action])) return;
  const paths = { publish: `/tasks/${id}/publish`, cancel: `/tasks/${id}/cancel`, confirm: `/tasks/${id}/confirm`, accept: `/tasks/${id}/bids/${control.dataset.bid}/accept`, block: `/users/${id}/block`, unblock: `/users/${id}/unblock` };
  if (!paths[action]) return;
  control.disabled = true;
  try { await api(paths[action], { method: 'PATCH' }); state.user = await api('/users/me'); if (['block','unblock'].includes(action)) await renderAdmin(); else await renderTask(id); toast('Изменения сохранены'); }
  catch (error) { toast(error.message); if (!['block','unblock'].includes(action)) await renderTask(id).catch(() => {}); }
  finally { control.disabled = false; }
});

render();
