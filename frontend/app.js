// --- Translations ---
const LANGS = {
  ru: {
    loading: 'загрузка...', not_authorized: 'не авторизован',
    offline: 'offline', viewers: 'viewers',
    quit: 'Выход', logout_title: 'Выйти из аккаунта',
    auth_hint: 'Войдите через аккаунт стримера.', auth_btn: 'Войти через Twitch',
    active_prediction: 'Активная ставка', templates: 'Шаблоны', create_prediction: 'Создать ставку',
    status_open: 'открыта', status_active: 'активна',
    participants: 'участников', points: 'поинтов',
    stop_accept: 'Стоп-приём', cancel_btn: 'Отменить', outcome_label: 'Исход:',
    question_label: 'Вопрос', question_hint: '(макс. 45 симв.)',
    question_placeholder: 'Победим в этой игре?', duration_label: 'Время, мин',
    add_outcome: '+ добавить вариант',
    outcome_placeholder: 'Вариант {n} (макс. 25 симв.)',
    max_outcomes: 'максимум 10 вариантов', outcomes_left: 'осталось {n}',
    launch: 'Запустить', save_template: 'Сохранить шаблон',
    template_name_placeholder: 'Название шаблона', save: 'Сохранить',
    no_templates: 'Нет шаблонов. Создайте ставку и нажмите «Сохранить шаблон».',
    loading_templates: 'Загрузка...', templates_load_error: 'Не удалось загрузить шаблоны',
    delete_confirm: 'Удалить шаблон?', template_saved: 'Шаблон сохранён',
    template_deleted: 'Шаблон удалён', run: 'Запустить',
    min_2_outcomes: 'Минимум 2 варианта', enter_template_name: 'Введи название шаблона',
    enter_question: 'Введи вопрос для ставки', need_2_outcomes: 'Нужно минимум 2 варианта',
    prediction_launched: 'Ставка запущена', prediction_resolved: 'Ставка завершена',
    prediction_cancelled: 'Ставка отменена',
    error_prefix: 'Ошибка: ', launch_error: 'Ошибка запуска: ',
    auth_error: 'Ошибка авторизации: ',
    cancel_confirm: 'Отменить ставку? Поинты вернутся участникам.',
    resolve_confirm: 'Засчитать исход: «{title}»?',
    quit_confirm: 'Выйти из приложения?',
    yes: 'Да', no: 'Нет', dur_min: 'мин', dur_sec: 'сек', delete_title: 'Удалить',
    persons: 'чел', modal_ok: 'Подтвердить', modal_cancel: 'Отмена',
    // Server error codes
    err_question_empty: 'Нужен вопрос для ставки',
    err_question_long: 'Вопрос слишком длинный (макс. 45 символов)',
    err_min_outcomes: 'Нужно минимум 2 варианта',
    err_max_outcomes: 'Максимум 10 вариантов',
    err_outcome_empty: 'Вариант не может быть пустым',
    err_outcome_long: 'Вариант слишком длинный (макс. 25 символов)',
    err_duration_range: 'Длительность: от 1 до 30 минут',
    err_template_name: 'Нужно название шаблона',
    err_save_failed: 'Не удалось сохранить',
    err_index_range: 'Шаблон не найден',
    err_auth_start: 'Не удалось начать авторизацию',
    session_expired: 'Сессия истекла, войдите снова',
  },
  uk: {
    loading: 'завантаження...', not_authorized: 'не авторизовано',
    offline: 'offline', viewers: 'viewers',
    quit: 'Вихід', logout_title: 'Вийти з акаунту',
    auth_hint: 'Увійдіть через акаунт стримера.', auth_btn: 'Увійти через Twitch',
    active_prediction: 'Активна ставка', templates: 'Шаблони', create_prediction: 'Створити ставку',
    status_open: 'відкрита', status_active: 'активна',
    participants: 'учасників', points: 'поінтів',
    stop_accept: 'Стоп-прийом', cancel_btn: 'Скасувати', outcome_label: 'Результат:',
    question_label: 'Питання', question_hint: '(макс. 45 симв.)',
    question_placeholder: 'Переможемо в цій грі?', duration_label: 'Час, хв',
    add_outcome: '+ додати варіант',
    outcome_placeholder: 'Варіант {n} (макс. 25 симв.)',
    max_outcomes: 'максимум 10 варіантів', outcomes_left: 'залишилось {n}',
    launch: 'Запустити', save_template: 'Зберегти шаблон',
    template_name_placeholder: 'Назва шаблону', save: 'Зберегти',
    no_templates: 'Немає шаблонів. Створіть ставку та натисніть «Зберегти шаблон».',
    loading_templates: 'Завантаження...', templates_load_error: 'Не вдалося завантажити шаблони',
    delete_confirm: 'Видалити шаблон?', template_saved: 'Шаблон збережено',
    template_deleted: 'Шаблон видалено', run: 'Запустити',
    min_2_outcomes: 'Мінімум 2 варіанти', enter_template_name: 'Введіть назву шаблону',
    enter_question: 'Введіть питання для ставки', need_2_outcomes: 'Потрібно мінімум 2 варіанти',
    prediction_launched: 'Ставку запущено', prediction_resolved: 'Ставку завершено',
    prediction_cancelled: 'Ставку скасовано',
    error_prefix: 'Помилка: ', launch_error: 'Помилка запуску: ',
    auth_error: 'Помилка авторизації: ',
    cancel_confirm: 'Скасувати ставку? Поінти повернуться учасникам.',
    resolve_confirm: 'Зарахувати результат: «{title}»?',
    quit_confirm: 'Вийти з програми?',
    yes: 'Так', no: 'Ні', dur_min: 'хв', dur_sec: 'сек', delete_title: 'Видалити',
    persons: 'осіб', modal_ok: 'Підтвердити', modal_cancel: 'Скасувати',
    err_question_empty: 'Потрібне питання для ставки',
    err_question_long: 'Питання занадто довге (макс. 45 символів)',
    err_min_outcomes: 'Потрібно мінімум 2 варіанти',
    err_max_outcomes: 'Максимум 10 варіантів',
    err_outcome_empty: 'Варіант не може бути порожнім',
    err_outcome_long: 'Варіант занадто довгий (макс. 25 символів)',
    err_duration_range: 'Тривалість: від 1 до 30 хвилин',
    err_template_name: 'Потрібна назва шаблону',
    err_save_failed: 'Не вдалося зберегти',
    err_index_range: 'Шаблон не знайдено',
    err_auth_start: 'Не вдалося розпочати авторизацію',
    session_expired: 'Сесія закінчилася, увійдіть знову',
  },
  en: {
    loading: 'loading...', not_authorized: 'not authorized',
    offline: 'offline', viewers: 'viewers',
    quit: 'Quit', logout_title: 'Log out',
    auth_hint: 'Sign in with the streamer\'s account.', auth_btn: 'Sign in with Twitch',
    active_prediction: 'Active Prediction', templates: 'Templates', create_prediction: 'Create Prediction',
    status_open: 'open', status_active: 'active',
    participants: 'participants', points: 'points',
    stop_accept: 'Lock', cancel_btn: 'Cancel', outcome_label: 'Outcome:',
    question_label: 'Question', question_hint: '(max 45 chars)',
    question_placeholder: 'Will we win this game?', duration_label: 'Time, min',
    add_outcome: '+ add outcome',
    outcome_placeholder: 'Outcome {n} (max 25 chars)',
    max_outcomes: 'max 10 outcomes', outcomes_left: '{n} left',
    launch: 'Launch', save_template: 'Save Template',
    template_name_placeholder: 'Template name', save: 'Save',
    no_templates: 'No templates. Create a prediction and click "Save Template".',
    loading_templates: 'Loading...', templates_load_error: 'Failed to load templates',
    delete_confirm: 'Delete template?', template_saved: 'Template saved',
    template_deleted: 'Template deleted', run: 'Launch',
    min_2_outcomes: 'Minimum 2 outcomes', enter_template_name: 'Enter template name',
    enter_question: 'Enter prediction question', need_2_outcomes: 'Need at least 2 outcomes',
    prediction_launched: 'Prediction launched', prediction_resolved: 'Prediction resolved',
    prediction_cancelled: 'Prediction cancelled',
    error_prefix: 'Error: ', launch_error: 'Launch error: ',
    auth_error: 'Auth error: ',
    cancel_confirm: 'Cancel prediction? Points will be refunded.',
    resolve_confirm: 'Resolve outcome: "{title}"?',
    quit_confirm: 'Exit the application?',
    yes: 'Yes', no: 'No', dur_min: 'min', dur_sec: 'sec', delete_title: 'Delete',
    persons: '', modal_ok: 'Confirm', modal_cancel: 'Cancel',
    err_question_empty: 'Prediction question is required',
    err_question_long: 'Question is too long (max 45 characters)',
    err_min_outcomes: 'Need at least 2 outcomes',
    err_max_outcomes: 'Maximum 10 outcomes',
    err_outcome_empty: 'Outcome cannot be empty',
    err_outcome_long: 'Outcome is too long (max 25 characters)',
    err_duration_range: 'Duration: 1 to 30 minutes',
    err_template_name: 'Template name is required',
    err_save_failed: 'Failed to save',
    err_index_range: 'Template not found',
    err_auth_start: 'Failed to start authorization',
    session_expired: 'Session expired, please sign in again',
  }
};

let currentLang = 'ru';

function t(key, params) {
  let str = (LANGS[currentLang] && LANGS[currentLang][key]) || LANGS.ru[key] || key;
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      str = str.replace('{' + k + '}', v);
    }
  }
  return str;
}

function translateError(msg) {
  if (typeof msg === 'string' && msg.startsWith('err:')) {
    return t(msg.replace(':', '_'));
  }
  return msg;
}

function setLang(lang) {
  if (!LANGS[lang]) lang = 'ru';
  currentLang = lang;
  localStorage.setItem('lang', lang);
  document.documentElement.lang = lang;
  document.getElementById('lang-select').value = lang;
  applyLang();
}

function applyLang() {
  document.querySelectorAll('[data-i18n]').forEach(el => {
    el.textContent = t(el.dataset.i18n);
  });
  document.querySelectorAll('[data-i18n-placeholder]').forEach(el => {
    el.placeholder = t(el.dataset.i18nPlaceholder);
  });
  document.querySelectorAll('[data-i18n-title]').forEach(el => {
    el.title = t(el.dataset.i18nTitle);
  });
  reindexOutcomes();
  updateOcControls();
  if (_uiReady) {
    renderTemplates(_templateCache);
    renderActive(_activePrediction);
    updateStreamBadge();
  }
}

// --- State ---
let _templateCache = [];
let _activePrediction = null;
let _streamData = null;
let _uiReady = false;
let _devMode = false;
let _devMock = null;
let _authExpired = false;

// --- Init ---
async function init() {
  try {
    const status = await fetch('/api/status').then(r => r.json());
    if (status.authenticated) {
      showMainUI(status.login);
    } else {
      showAuthScreen();
    }
  } catch (_) {
    showAuthScreen();
  }
}

function showAuthScreen() {
  document.getElementById('auth-screen').style.display = '';
  document.getElementById('main-ui').style.display = 'none';
  const hdr = document.getElementById('hdr-status');
  if (hdr) hdr.textContent = t('not_authorized');
}

function handleAuthExpired() {
  if (_authExpired) return;
  _authExpired = true;
  toast(t('session_expired'));
  showAuthScreen();
}

const LOGOUT_SVG = '<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/></svg>';

function showMainUI(login) {
  document.getElementById('auth-screen').style.display = 'none';
  document.getElementById('main-ui').style.display = '';

  const header = document.querySelector('header');
  const hdrRight = document.getElementById('hdr-right');

  const hdrStatus = document.getElementById('hdr-status');
  if (hdrStatus) hdrStatus.remove();

  const userRow = document.createElement('div');
  userRow.className = 'hdr-user-row';

  const userPill = document.createElement('span');
  userPill.className = 'pill pill-user';
  userPill.textContent = login;
  userRow.appendChild(userPill);

  const logoutBtn = document.createElement('button');
  logoutBtn.className = 'hdr-btn hdr-btn-logout';
  logoutBtn.innerHTML = LOGOUT_SVG;
  logoutBtn.setAttribute('data-i18n-title', 'logout_title');
  logoutBtn.title = t('logout_title');
  logoutBtn.onclick = () => { fetch('/auth/logout', {method: 'POST'}).then(() => location.reload()); };
  userRow.appendChild(logoutBtn);

  const streamBadge = document.createElement('span');
  streamBadge.className = 'pill pill-off';
  streamBadge.id = 'stream-badge';
  streamBadge.textContent = t('offline');
  userRow.appendChild(streamBadge);

  header.insertBefore(userRow, hdrRight);

  _uiReady = true;

  addOc(t('yes')); addOc(t('no'));
  pollPrediction();
  pollStream();
  loadTemplates();
  setInterval(pollPrediction, 5000);
  setInterval(pollStream, 15000);
}

function startAuth() {
  fetch('/auth/start', { method: 'POST' })
    .then(r => r.json())
    .then(data => {
      if (data.error) { toast(t('auth_error') + translateError(data.error)); return; }
      if (data.url) pollAuthDone();
    })
    .catch(e => toast(t('auth_error') + e.message));
}

let _authPollInterval = null;
function pollAuthDone() {
  if (_authPollInterval) clearInterval(_authPollInterval);
  let attempts = 0;
  _authPollInterval = setInterval(async () => {
    if (++attempts > 150) { clearInterval(_authPollInterval); _authPollInterval = null; return; }
    try {
      const status = await fetch('/api/status').then(r => r.json());
      if (status.authenticated) {
        clearInterval(_authPollInterval);
        _authPollInterval = null;
        location.reload();
      }
    } catch (_) {}
  }, 2000);
}

// --- Toast ---
let _toastTimer;
function toast(msg, type) {
  type = type || 'err';
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.className = 'show ' + type;
  clearTimeout(_toastTimer);
  _toastTimer = setTimeout(() => { el.className = ''; }, 3500);
}

// --- Confirm modal (confirm() doesn't work in Wails WebView) ---
function showConfirm(msg, onOk) {
  const overlay = document.getElementById('modal-overlay');
  const msgEl = document.getElementById('modal-msg');
  const okBtn = document.getElementById('modal-ok');
  const cancelBtn = document.getElementById('modal-cancel');
  msgEl.textContent = msg;
  overlay.classList.add('show');
  const close = () => { overlay.classList.remove('show'); okBtn.onclick = null; cancelBtn.onclick = null; };
  okBtn.onclick = () => { close(); onOk(); };
  cancelBtn.onclick = close;
  overlay.onclick = (e) => { if (e.target === overlay) close(); };
}

// --- Outcome inputs ---
let _nextOcId = 0;

function ocCount() {
  return document.querySelectorAll('#oc-list .oc-input-row').length;
}

function reindexOutcomes() {
  document.querySelectorAll('#oc-list .oc-input-row').forEach((row, i) => {
    const inp = row.querySelector('input');
    if (inp) inp.placeholder = t('outcome_placeholder', { n: i + 1 });
    const del = row.querySelector('.btn-del');
    if (del) del.title = t('delete_title');
  });
}

function updateOcControls() {
  const n = ocCount();
  const btn = document.getElementById('btn-add-oc');
  const hint = document.getElementById('oc-hint');
  if (btn) btn.style.display = n >= 10 ? 'none' : '';
  if (hint) {
    if (n >= 10) hint.textContent = t('max_outcomes');
    else if (n >= 8) hint.textContent = t('outcomes_left', { n: 10 - n });
    else hint.textContent = '';
  }
}

function addOc(val) {
  if (ocCount() >= 10) return;
  _nextOcId++;
  const id = 'oc' + _nextOcId;
  const row = document.createElement('div');
  row.className = 'oc-input-row';
  row.id = 'row-' + id;
  const n = ocCount() + 1;
  row.innerHTML = `<input class="inp" type="text" id="${id}" maxlength="25" placeholder="${t('outcome_placeholder', { n })}" value="${esc(val || '')}">
    <button class="btn-del" onclick="removeOc('${id}')" title="${esc(t('delete_title'))}">✕</button>`;
  document.getElementById('oc-list').appendChild(row);
  updateOcControls();
}

function removeOc(id) {
  if (ocCount() <= 2) { toast(t('min_2_outcomes')); return; }
  document.getElementById('row-' + id).remove();
  reindexOutcomes();
  updateOcControls();
}

function getOcValues() {
  return [...document.querySelectorAll('#oc-list input')].map(i => i.value.trim()).filter(Boolean);
}

// --- Save row toggle ---
function toggleSaveRow() {
  const r = document.getElementById('save-row');
  r.classList.toggle('show');
  if (r.classList.contains('show')) document.getElementById('f-tmpl-name').focus();
}

// --- Stream badge ---
function updateStreamBadge() {
  const b = document.getElementById('stream-badge');
  if (!b) return;
  if (_streamData && _streamData.Live) {
    b.innerHTML = '<b class="live-label">LIVE</b> ' + (_streamData.ViewerCount || 0).toLocaleString(currentLang);
    b.className = 'pill pill-live';
  } else {
    b.textContent = t('offline');
    b.className = 'pill pill-off';
  }
}

async function pollStream() {
  if (_devMode) return;
  try {
    const r = await fetch('/stream/status');
    if (r.status === 401) { handleAuthExpired(); return; }
    _streamData = r.ok ? await r.json() : null;
    updateStreamBadge();
  } catch (_) {}
}

// --- Templates ---
function fmtDur(sec) {
  const m = Math.floor(sec / 60), s = sec % 60;
  return s ? m + ' ' + t('dur_min') + ' ' + s + ' ' + t('dur_sec') : m + ' ' + t('dur_min');
}
function esc(s) {
  return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');
}

async function loadTemplates() {
  try {
    const list = await fetch('/templates').then(r => r.json());
    _templateCache = list || [];
    renderTemplates(_templateCache);
  } catch (_) {
    document.getElementById('tmpl-grid').innerHTML = '<div class="no-templates">' + esc(t('templates_load_error')) + '</div>';
  }
}

function renderTemplates(list) {
  const g = document.getElementById('tmpl-grid');
  if (!list || !list.length) {
    g.innerHTML = '<div class="no-templates">' + esc(t('no_templates')) + '</div>';
    return;
  }
  const timerSvg = '<svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>';
  g.innerHTML = list.map(tmpl => {
    const delBtn = '<button class="btn-del" onclick="deleteTmpl(' + tmpl.index + ')" title="' + esc(t('delete_title')) + '">✕</button>';
    const durMin = Math.floor(tmpl.duration_seconds / 60);
    return '<div class="tmpl-card">'
      + '<div class="tmpl-top"><div>'
      + '<div class="tmpl-name">' + esc(tmpl.name) + '</div>'
      + '<div class="tmpl-question">&ldquo;' + esc(tmpl.title) + '&rdquo;</div>'
      + '</div>' + delBtn + '</div>'
      + '<div class="tmpl-outcomes-list">' + (tmpl.outcomes || []).map(esc).join(' · ') + '</div>'
      + '<div class="tmpl-footer">'
      + '<button class="btn-run" onclick="startTmpl(' + tmpl.index + ')" data-tmpl' + ((_activePrediction || _devMock) ? ' disabled' : '') + '>' + esc(t('run')) + '</button>'
      + '<div class="tmpl-dur-badge">' + timerSvg + ' ' + durMin + ' ' + esc(t('dur_min')) + '</div>'
      + '</div>'
      + '</div>';
  }).join('');
}

async function saveTemplate() {
  const name = document.getElementById('f-tmpl-name').value.trim();
  const title = document.getElementById('f-title').value.trim();
  const outcomes = getOcValues();
  const dur = (parseInt(document.getElementById('f-dur').value) || 2) * 60;
  if (!name) { toast(t('enter_template_name')); return; }
  if (!title) { toast(t('enter_question')); return; }
  if (outcomes.length < 2) { toast(t('need_2_outcomes')); return; }
  try {
    await post('/templates/save', { name, title, outcomes, duration_seconds: dur });
    toast(t('template_saved') + ': ' + name, 'ok');
    document.getElementById('f-tmpl-name').value = '';
    document.getElementById('save-row').classList.remove('show');
    loadTemplates();
  } catch (e) { toast(t('error_prefix') + e.message); }
}

function deleteTmpl(index) {
  showConfirm(t('delete_confirm'), async () => {
    try {
      await post('/templates/delete', { user_index: index });
      toast(t('template_deleted'), 'ok');
      loadTemplates();
    } catch (e) { toast(t('error_prefix') + e.message); }
  });
}

// --- Active prediction ---
let _predTimerInterval = null;
let _currentPredId = null;

function renderActive(p) {
  const card = document.getElementById('active-card');
  const busy = !!p;
  const lb = document.getElementById('btn-launch');
  if (lb) lb.disabled = busy;
  document.querySelectorAll('[data-tmpl]').forEach(b => b.disabled = busy);

  if (!p) {
    card.style.display = 'none';
    stopPredTimer();
    _currentPredId = null;
    return;
  }
  card.style.display = 'block';
  _currentPredId = p.id;

  document.getElementById('pred-title').textContent = p.title;
  const badge = document.getElementById('pred-badge');
  badge.textContent = p.status === 'ACTIVE' ? t('status_open') : t('status_active');
  badge.className = 'badge badge-' + p.status;

  // Lock button: only visible when ACTIVE
  const lockBtn = document.getElementById('pred-lock');
  lockBtn.textContent = t('stop_accept');
  if (p.status === 'ACTIVE') {
    lockBtn.style.display = '';
    lockBtn.onclick = () => lockPred(p.id);
  } else {
    lockBtn.style.display = 'none';
  }

  // Cancel button
  const cancelBtn = document.getElementById('pred-cancel');
  cancelBtn.textContent = t('cancel_btn');
  cancelBtn.onclick = () => cancelPred(p.id);

  // Timer: only for ACTIVE
  if (p.status === 'ACTIVE') {
    startPredTimer(p);
  } else {
    stopPredTimer();
    document.getElementById('pred-timer').textContent = '';
  }

  const total = (p.outcomes || []).reduce((s, o) => s + (o.channel_points || 0), 0);
  const users = (p.outcomes || []).reduce((s, o) => s + (o.users || 0), 0);
  document.getElementById('pred-meta').textContent = users + ' ' + t('participants') + ' · ' + total.toLocaleString(currentLang) + ' ' + t('points');

  // Clickable outcomes — click to resolve with confirmation
  document.getElementById('pred-outcomes').innerHTML = (p.outcomes || []).map((o, i) =>
    `<div class="oc oc${i % 4} oc-clickable" data-pred-id="${esc(p.id)}" data-outcome-id="${esc(o.id)}" data-outcome-title="${esc(o.title)}">`
    + `<div class="oc-t">${esc(o.title)}</div>`
    + `<div class="oc-s">${o.users || 0} ${t('persons')} · ${(o.channel_points || 0).toLocaleString(currentLang)} pts</div>`
    + `</div>`
  ).join('');
  equalizeOutcomes();
}

function equalizeOutcomes() {
  const items = [...document.querySelectorAll('#pred-outcomes .oc')];
  if (items.length < 2) return;
  // flex: 0 0 max-content — grow=0 so item doesn't fill the row, basis=max-content so it's its natural size
  items.forEach(el => { el.style.flex = '0 0 max-content'; });
  const maxW = Math.max(...items.map(el => el.offsetWidth));
  items.forEach(el => { el.style.flex = ''; el.style.minWidth = maxW + 'px'; });
}

function startPredTimer(p) {
  stopPredTimer();
  const timerEl = document.getElementById('pred-timer');
  if (!p.created_at || !p.prediction_window) {
    timerEl.textContent = '';
    return;
  }
  const deadline = new Date(p.created_at).getTime() + p.prediction_window * 1000;
  const tick = () => {
    const left = Math.max(0, Math.ceil((deadline - Date.now()) / 1000));
    if (left <= 0) {
      // Timer expired — hide timer and lock button (Twitch auto-locks)
      timerEl.textContent = '';
      timerEl.classList.remove('pred-timer-warn');
      document.getElementById('pred-lock').style.display = 'none';
      stopPredTimer();
      return;
    }
    const m = Math.floor(left / 60);
    const s = left % 60;
    timerEl.textContent = m + ':' + String(s).padStart(2, '0');
    if (left <= 30) timerEl.classList.add('pred-timer-warn');
    else timerEl.classList.remove('pred-timer-warn');
  };
  tick();
  _predTimerInterval = setInterval(tick, 1000);
}

function stopPredTimer() {
  if (_predTimerInterval) { clearInterval(_predTimerInterval); _predTimerInterval = null; }
}

// --- API ---
async function post(url, body) {
  const r = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  if (r.status === 401) { handleAuthExpired(); throw new Error(t('session_expired')); }
  const d = await r.json();
  if (!r.ok || d.error) throw new Error(translateError(d.error || 'HTTP ' + r.status));
  return d;
}

async function shutdownApp() {
  try { await fetch('/shutdown', { method: 'POST' }); } catch {}
}

async function pollPrediction() {
  if (_devMode) return;
  try {
    const r = await fetch('/predictions/active');
    if (r.status === 401) { handleAuthExpired(); return; }
    _activePrediction = r.ok ? await r.json() : null;
    renderActive(_activePrediction);
  } catch (_) {}
}

async function launchCustom() {
  const title = document.getElementById('f-title').value.trim();
  const outcomes = getOcValues();
  const dur = (parseInt(document.getElementById('f-dur').value) || 2) * 60;
  if (!title) { toast(t('enter_question')); return; }
  if (outcomes.length < 2) { toast(t('need_2_outcomes')); return; }
  try {
    _activePrediction = await post('/predictions/launch', { title, outcomes, duration_seconds: dur });
    renderActive(_activePrediction);
    toast(t('prediction_launched'), 'ok');
  } catch (e) { toast(t('launch_error') + e.message); }
}

async function startTmpl(index) {
  try {
    _activePrediction = await post('/predictions/start', { index });
    renderActive(_activePrediction);
    toast(t('prediction_launched'), 'ok');
  } catch (e) { toast(t('error_prefix') + e.message); }
}

async function lockPred(id) {
  if (_devMode) {
    if (_devMock) {
      _devMock = Object.assign({}, _devMock, { status: 'LOCKED' });
      renderActive(_devMock);
    }
    devLog('dev: lock → LOCKED');
    return;
  }
  try {
    _activePrediction = await post('/predictions/lock', { id });
    renderActive(_activePrediction);
  } catch (e) { toast(t('error_prefix') + e.message); }
}

function confirmResolve(id, outcome_id, title) {
  if (_devMode) {
    showConfirm(t('resolve_confirm', { title }), () => {
      _devMock = null;
      renderActive(null);
      devLog('dev: resolve "' + title + '" → cleared');
    });
    return;
  }
  showConfirm(t('resolve_confirm', { title }), () => resolvePred(id, outcome_id));
}

async function resolvePred(id, outcome_id) {
  try {
    await post('/predictions/resolve', { id, outcome_id });
    _activePrediction = null;
    renderActive(null);
    toast(t('prediction_resolved'), 'ok');
  } catch (e) { toast(t('error_prefix') + e.message); }
}

function cancelPred(id) {
  if (_devMode) {
    showConfirm(t('cancel_confirm'), () => {
      devClearPrediction();
      devLog('dev: cancel → cleared');
    });
    return;
  }
  showConfirm(t('cancel_confirm'), async () => {
    try {
      await post('/predictions/cancel', { id });
      _activePrediction = null;
      renderActive(null);
      toast(t('prediction_cancelled'), 'ok');
    } catch (e) { toast(t('error_prefix') + e.message); }
  });
}

// --- Quit confirmation ---
function confirmQuit() {
  showConfirm(t('quit_confirm'), shutdownApp);
}

// --- Dev mode ---
let _devClickCount = 0;
let _devClickTimer = null;

function initDevTrigger() {
  const h1 = document.querySelector('header h1');
  if (!h1) return;
  h1.style.cursor = 'default';
  h1.addEventListener('click', () => {
    _devClickCount++;
    clearTimeout(_devClickTimer);
    _devClickTimer = setTimeout(() => { _devClickCount = 0; }, 600);
    if (_devClickCount >= 3) {
      _devClickCount = 0;
      toggleDevMode();
    }
  });
}

function toggleDevMode() {
  _devMode = !_devMode;
  if (_devMode) {
    let panel = document.getElementById('dev-panel');
    if (!panel) {
      panel = createDevPanel();
      document.querySelector('main').appendChild(panel);
    }
    panel.style.display = '';
    devLog('Dev mode ON — polling paused');
  } else {
    _devMock = null;
    const panel = document.getElementById('dev-panel');
    if (panel) panel.style.display = 'none';
    pollPrediction();
    pollStream();
  }
}

function devLog(msg) {
  const log = document.getElementById('dev-log');
  if (!log) return;
  const ts = new Date().toLocaleTimeString('en', { hour12: false });
  const entry = document.createElement('div');
  entry.className = 'dev-log-entry';
  entry.textContent = ts + '  ' + msg;
  log.appendChild(entry);
  log.scrollTop = log.scrollHeight;
}

function createDevOcRow(num) {
  const row = document.createElement('div');
  row.className = 'dev-oc-row';
  row.innerHTML =
    '<span class="dev-oc-num">' + num + '</span>' +
    '<input class="dev-inp dev-inp-title" type="text" placeholder="outcome ' + num + '">' +
    '<input class="dev-inp dev-inp-sm" type="number" value="0" placeholder="users">' +
    '<input class="dev-inp dev-inp-md" type="number" value="0" placeholder="pts">' +
    '<button class="dev-oc-remove" onclick="devRemoveOcRow(this)" title="remove">×</button>';
  return row;
}

function devAddOcRow() {
  const list = document.getElementById('dev-oc-list');
  const rows = list.querySelectorAll('.dev-oc-row');
  if (rows.length >= 10) return;
  list.appendChild(createDevOcRow(rows.length + 1));
  devUpdateOcRows();
}

function devRemoveOcRow(btn) {
  const list = document.getElementById('dev-oc-list');
  if (list.querySelectorAll('.dev-oc-row').length <= 2) return;
  btn.closest('.dev-oc-row').remove();
  devUpdateOcRows();
}

function devUpdateOcRows(listEl) {
  const list = listEl || document.getElementById('dev-oc-list');
  if (!list) return;
  const rows = list.querySelectorAll('.dev-oc-row');
  rows.forEach((row, i) => {
    row.querySelector('.dev-oc-num').textContent = i + 1;
    const inp = row.querySelector('.dev-inp-title');
    if (inp) inp.placeholder = 'outcome ' + (i + 1);
    const rmBtn = row.querySelector('.dev-oc-remove');
    if (rmBtn) rmBtn.style.visibility = rows.length > 2 ? '' : 'hidden';
  });
  const addBtn = list.closest('#dev-panel') ? list.closest('#dev-panel').querySelector('#dev-add-oc-btn') : document.getElementById('dev-add-oc-btn');
  if (addBtn) addBtn.disabled = rows.length >= 10;
}

function createDevPanel() {
  const panel = document.createElement('div');
  panel.id = 'dev-panel';
  panel.className = 'dev-panel';
  panel.innerHTML =
    '<div class="dev-hdr">' +
      '<span class="dev-title">⚙ DEV MODE — polling paused</span>' +
      '<button class="dev-btn dev-btn-exit" onclick="toggleDevMode()">✕ exit dev</button>' +
    '</div>' +
    '<div class="dev-cols">' +
      '<div class="dev-col">' +
        '<div class="dev-section-title">Mock prediction</div>' +
        '<div class="dev-row">' +
          '<select id="dev-pred-status" class="dev-inp">' +
            '<option value="ACTIVE">ACTIVE</option>' +
            '<option value="LOCKED">LOCKED</option>' +
          '</select>' +
          '<input id="dev-pred-window" class="dev-inp dev-inp-sm" type="number" value="120" title="window (sec)">' +
          '<span class="dev-label">sec</span>' +
        '</div>' +
        '<div class="dev-row">' +
          '<input id="dev-pred-title" class="dev-inp dev-inp-wide" type="text" placeholder="Prediction title">' +
        '</div>' +
        '<div class="dev-oc-header"><span>title</span><span>users</span><span>pts</span></div>' +
        '<div id="dev-oc-list"></div>' +
        '<div style="margin-bottom:8px">' +
          '<button id="dev-add-oc-btn" class="dev-btn" onclick="devAddOcRow()">+ outcome</button>' +
        '</div>' +
        '<div class="dev-row">' +
          '<button class="dev-btn" onclick="devRenderPrediction()">Render</button>' +
          '<button class="dev-btn" onclick="devLoadCurrent()">Load current</button>' +
          '<button class="dev-btn dev-btn-danger" onclick="devClearPrediction()">Clear</button>' +
        '</div>' +
        '<div class="dev-section-title" style="margin-top:12px">Mock stream</div>' +
        '<div class="dev-row">' +
          '<label class="dev-check-label"><input id="dev-stream-live" type="checkbox"> Live</label>' +
          '<input id="dev-stream-viewers" class="dev-inp dev-inp-sm" type="number" value="0" placeholder="viewers">' +
          '<button class="dev-btn" onclick="devApplyStream()">Apply</button>' +
        '</div>' +
      '</div>' +
      '<div class="dev-col dev-log-col">' +
        '<div class="dev-section-title">Log</div>' +
        '<div id="dev-log" class="dev-log"></div>' +
        '<button class="dev-btn" style="margin-top:4px;font-size:0.68rem" onclick="document.getElementById(\'dev-log\').innerHTML=\'\'">clear log</button>' +
      '</div>' +
    '</div>';

  const list = panel.querySelector('#dev-oc-list');
  list.appendChild(createDevOcRow(1));
  list.appendChild(createDevOcRow(2));
  devUpdateOcRows(list);

  return panel;
}

function devRenderPrediction() {
  const status = document.getElementById('dev-pred-status').value;
  const title = document.getElementById('dev-pred-title').value || 'Mock Prediction';
  const predWindow = parseInt(document.getElementById('dev-pred-window').value) || 120;
  const outcomes = [];
  document.querySelectorAll('#dev-oc-list .dev-oc-row').forEach((row, i) => {
    const titleInp = row.querySelector('.dev-inp-title');
    if (!titleInp || !titleInp.value.trim()) return;
    const usersInp = row.querySelector('.dev-inp-sm');
    const ptsInp = row.querySelector('.dev-inp-md');
    outcomes.push({
      id: 'dev-oc' + (i + 1),
      title: titleInp.value.trim(),
      users: parseInt(usersInp ? usersInp.value : '0') || 0,
      channel_points: parseInt(ptsInp ? ptsInp.value : '0') || 0,
    });
  });
  if (outcomes.length < 2) { devLog('ERROR: need at least 2 outcomes'); return; }
  const secsElapsed = status === 'LOCKED' ? predWindow + 60 : 0;
  const mock = {
    id: 'dev-mock', title, status,
    prediction_window: predWindow,
    created_at: new Date(Date.now() - secsElapsed * 1000).toISOString(),
    outcomes,
  };
  _devMock = mock;
  renderActive(mock);
  devLog('renderActive: "' + title + '" [' + status + '] ' + outcomes.length + ' outcomes');
}

function devLoadCurrent() {
  if (!_activePrediction) { devLog('No active prediction'); return; }
  const p = _activePrediction;
  document.getElementById('dev-pred-status').value = p.status || 'ACTIVE';
  document.getElementById('dev-pred-title').value = p.title || '';
  document.getElementById('dev-pred-window').value = p.prediction_window || 120;
  const list = document.getElementById('dev-oc-list');
  const needed = Math.max(2, (p.outcomes || []).length);
  while (list.querySelectorAll('.dev-oc-row').length < needed)
    list.appendChild(createDevOcRow(list.querySelectorAll('.dev-oc-row').length + 1));
  while (list.querySelectorAll('.dev-oc-row').length > needed)
    list.lastElementChild.remove();
  devUpdateOcRows();
  list.querySelectorAll('.dev-oc-row').forEach((row, i) => {
    const o = (p.outcomes || [])[i];
    const tEl = row.querySelector('.dev-inp-title');
    const uEl = row.querySelector('.dev-inp-sm');
    const pEl = row.querySelector('.dev-inp-md');
    if (tEl) tEl.value = o ? o.title || '' : '';
    if (uEl) uEl.value = o ? o.users || 0 : 0;
    if (pEl) pEl.value = o ? o.channel_points || 0 : 0;
  });
  devLog('Loaded: "' + p.title + '" [' + p.status + ']');
}

function devClearPrediction() {
  _devMock = null;
  renderActive(null);
  devLog('renderActive(null)');
}

function devApplyStream() {
  const live = document.getElementById('dev-stream-live').checked;
  const viewers = parseInt(document.getElementById('dev-stream-viewers').value) || 0;
  _streamData = { Live: live, ViewerCount: viewers };
  updateStreamBadge();
  devLog('stream: ' + (live ? 'LIVE ' + viewers + ' viewers' : 'OFFLINE'));
}

// --- Delegated click listener for prediction outcomes ---
document.getElementById('pred-outcomes').addEventListener('click', function(e) {
  const card = e.target.closest('.oc-clickable');
  if (!card) return;
  confirmResolve(card.dataset.predId, card.dataset.outcomeId, card.dataset.outcomeTitle);
});

// --- Duration clamping ---
document.getElementById('f-dur').addEventListener('change', function() {
  let v = parseInt(this.value);
  if (isNaN(v) || v < 1) this.value = 1;
  else if (v > 30) this.value = 30;
});

// --- Start ---
setLang(localStorage.getItem('lang') || 'ru');
init();
initDevTrigger();
if (window.runtime && window.runtime.EventsOnMultiple) {
  window.runtime.EventsOnMultiple('window:close-requested', confirmQuit, -1);
}
