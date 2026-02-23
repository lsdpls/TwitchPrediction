// --- i18n: translation dictionaries for RU, UA, EN ---
const LANGS = {
  ru: {
    loading: 'загрузка...', not_authorized: 'не авторизован',
    offline: 'offline', reconnecting: 'reconnecting...', viewers: 'viewers',
    quit: 'Выход', logout_title: 'Выйти из аккаунта',
    auth_hint: 'Войдите через аккаунт стримера.', auth_btn: 'Войти через Twitch',
    auth_code_hint: 'Перейдите на страницу и введите код:',
    auth_code_copy: 'Скопировать', auth_code_copied: 'Скопировано!',
    auth_waiting: 'Ожидание авторизации...',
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
    // Server error code translations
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
    err_network: 'Нет соединения с Twitch',
    err_rate_limit: 'Слишком много запросов, подожди немного',
    err_forbidden: 'Нет прав для этого действия',
    err_twitch_server: 'Twitch временно недоступен',
    err_twitch_rejected: 'Twitch отклонил запрос',
    session_expired: 'Сессия истекла, войдите снова',
  },
  uk: {
    loading: 'завантаження...', not_authorized: 'не авторизовано',
    offline: 'offline', reconnecting: 'reconnecting...', viewers: 'viewers',
    quit: 'Вихід', logout_title: 'Вийти з акаунту',
    auth_hint: 'Увійдіть через акаунт стримера.', auth_btn: 'Увійти через Twitch',
    auth_code_hint: 'Перейдіть на сторінку та введіть код:',
    auth_code_copy: 'Скопіювати', auth_code_copied: 'Скопійовано!',
    auth_waiting: 'Очікування авторизації...',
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
    err_network: 'Немає з\'єднання з Twitch',
    err_rate_limit: 'Забагато запитів, зачекайте трохи',
    err_forbidden: 'Немає прав для цієї дії',
    err_twitch_server: 'Twitch тимчасово недоступний',
    err_twitch_rejected: 'Twitch відхилив запит',
    session_expired: 'Сесія закінчилася, увійдіть знову',
  },
  en: {
    loading: 'loading...', not_authorized: 'not authorized',
    offline: 'offline', reconnecting: 'reconnecting...', viewers: 'viewers',
    quit: 'Quit', logout_title: 'Log out',
    auth_hint: 'Sign in with the streamer\'s account.', auth_btn: 'Sign in with Twitch',
    auth_code_hint: 'Go to the page and enter the code:',
    auth_code_copy: 'Copy', auth_code_copied: 'Copied!',
    auth_waiting: 'Waiting for authorization...',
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
    err_network: 'No connection to Twitch',
    err_rate_limit: 'Too many requests, please wait',
    err_forbidden: 'No permission for this action',
    err_twitch_server: 'Twitch is temporarily unavailable',
    err_twitch_rejected: 'Twitch rejected the request',
    session_expired: 'Session expired, please sign in again',
  }
};

let currentLang = 'ru';

// Returns the translated string for a key, with optional {param} interpolation.
function t(key, params) {
  let str = (LANGS[currentLang] && LANGS[currentLang][key]) || LANGS.ru[key] || key;
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      str = str.replace('{' + k + '}', v);
    }
  }
  return str;
}

// Converts server error codes like "err:question_long" to localized messages.
function translateError(msg) {
  if (typeof msg === 'string' && msg.startsWith('err:')) {
    return t(msg.replace(':', '_'));
  }
  return msg;
}

// Switches the active language and re-renders all i18n elements.
function setLang(lang) {
  if (!LANGS[lang]) lang = 'ru';
  currentLang = lang;
  localStorage.setItem('lang', lang);
  document.documentElement.lang = lang;
  document.getElementById('lang-select').value = lang;
  applyLang();
}

// Applies translations to all elements with data-i18n, data-i18n-placeholder, data-i18n-title.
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

// --- Global state ---
let _templateCache = [];
let _activePrediction = null;
let _streamData = null;
let _eventsubConnected = true;
let _uiReady = false;
let _devMode = false;
let _devMock = null;
let _authExpired = false;

// Checks auth status on load and shows the appropriate screen.
async function init() {
  try {
    const status = await window.go.server.Server.GetStatus();
    if (status.authenticated) {
      showMainUI(status.login);
    } else {
      showAuthScreen();
    }
  } catch (_) {
    showAuthScreen();
  }
}

// Displays the login screen and hides the main UI.
function showAuthScreen() {
  const box = document.getElementById('auth-screen');
  box.innerHTML =
    '<p style="color:#555;margin-bottom:20px;" data-i18n="auth_hint">' + esc(t('auth_hint')) + '</p>' +
    '<button class="btn-twitch" onclick="startAuth()" data-i18n="auth_btn">' + esc(t('auth_btn')) + '</button>';
  box.style.display = '';
  document.getElementById('main-ui').style.display = 'none';
  const hdr = document.getElementById('hdr-status');
  if (hdr) hdr.textContent = t('not_authorized');
}

// Called once on 401 — shows toast and switches to login screen.
function handleAuthExpired() {
  if (_authExpired) return;
  _authExpired = true;
  toast(t('session_expired'));
  showAuthScreen();
}

const LOGOUT_SVG = '<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/></svg>';

// Builds the authenticated header (stream badge left, user + logout right), loads data, registers events.
function showMainUI(login) {
  document.getElementById('auth-screen').style.display = 'none';
  document.getElementById('main-ui').style.display = '';

  const hdrRight = document.getElementById('hdr-right');
  const langSelect = document.getElementById('lang-select');

  // Remove the pre-auth status pill
  const hdrStatus = document.getElementById('hdr-status');
  if (hdrStatus) hdrStatus.remove();

  // Stream badge: left side, after lang-select
  const streamBadge = document.createElement('span');
  streamBadge.className = 'pill pill-off';
  streamBadge.id = 'stream-badge';
  streamBadge.textContent = t('offline');
  langSelect.after(streamBadge);

  // User pill + logout: right side
  const userPill = document.createElement('span');
  userPill.className = 'pill pill-user';
  userPill.textContent = login;
  hdrRight.appendChild(userPill);

  const logoutBtn = document.createElement('button');
  logoutBtn.className = 'hdr-btn hdr-btn-logout';
  logoutBtn.innerHTML = LOGOUT_SVG;
  logoutBtn.setAttribute('data-i18n-title', 'logout_title');
  logoutBtn.title = t('logout_title');
  logoutBtn.onclick = async () => {
    try { await window.go.server.Server.Logout(); } catch (_) {}
    location.reload();
  };
  hdrRight.appendChild(logoutBtn);

  _uiReady = true;

  addOc(t('yes')); addOc(t('no'));

  // One-time data loads
  loadActivePrediction();
  loadStreamStatus();
  loadTemplates();
  registerEventListeners();
}

// Registers EventSub-driven event listeners from the Go backend.
function registerEventListeners() {
  window.runtime.EventsOn('prediction:update', (pred) => {
    if (pred && (pred.status === 'RESOLVED' || pred.status === 'CANCELED')) {
      _activePrediction = null;
      renderActive(null);
      return;
    }
    _activePrediction = pred;
    renderActive(pred);
  });

  window.runtime.EventsOn('stream:update', (data) => {
    _streamData = data;
    updateStreamBadge();
  });

  window.runtime.EventsOn('eventsub:status', (status) => {
    _eventsubConnected = (status === 'connected');
    updateStreamBadge();
  });

  window.runtime.EventsOn('auth:expired', handleAuthExpired);
}

// Initiates Device Code auth flow via Wails binding.
async function startAuth() {
  try {
    const info = await window.go.server.Server.StartDeviceAuth();
    showDeviceCode(info.user_code, info.verification_uri);
  } catch (e) {
    toast(t('auth_error') + translateError(String(e)));
  }
}

// Shows the device code UI: the user code, a copy button, and a waiting indicator.
function showDeviceCode(userCode, verificationURI) {
  const box = document.getElementById('auth-screen');
  box.innerHTML =
    '<p style="color:#555;margin-bottom:12px;">' + esc(t('auth_code_hint')) + '</p>' +
    '<a href="#" class="device-code-link" id="device-link">' + esc(verificationURI) + '</a>' +
    '<div class="device-code-box">' +
      '<span class="device-code" id="device-code">' + esc(userCode) + '</span>' +
      '<button class="btn-copy" id="btn-copy-code">' + esc(t('auth_code_copy')) + '</button>' +
    '</div>' +
    '<p class="device-waiting">' + esc(t('auth_waiting')) + '</p>';

  document.getElementById('device-link').onclick = (e) => {
    e.preventDefault();
    window.runtime.BrowserOpenURL(verificationURI);
  };

  document.getElementById('btn-copy-code').onclick = () => {
    navigator.clipboard.writeText(userCode).then(() => {
      const btn = document.getElementById('btn-copy-code');
      btn.textContent = t('auth_code_copied');
      setTimeout(() => { btn.textContent = t('auth_code_copy'); }, 2000);
    });
  };
}

// Shows a temporary notification (type: 'err' or 'ok'), auto-hides after 3.5s.
let _toastTimer;
function toast(msg, type) {
  type = type || 'err';
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.className = 'show ' + type;
  clearTimeout(_toastTimer);
  _toastTimer = setTimeout(() => { el.className = ''; }, 3500);
}

// Custom confirm dialog (native confirm() doesn't work in Wails WebView).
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

// --- Outcome inputs (dynamic form rows, max 10) ---
let _nextOcId = 0;

// Returns the number of outcome input rows currently in the form.
function ocCount() {
  return document.querySelectorAll('#oc-list .oc-input-row').length;
}

// Updates placeholders and delete-button titles after rows are added/removed.
function reindexOutcomes() {
  document.querySelectorAll('#oc-list .oc-input-row').forEach((row, i) => {
    const inp = row.querySelector('input');
    if (inp) inp.placeholder = t('outcome_placeholder', { n: i + 1 });
    const del = row.querySelector('.btn-del');
    if (del) del.title = t('delete_title');
  });
}

// Shows/hides the "add outcome" button and displays remaining count hint.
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

// Appends a new outcome input row with an optional default value.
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

// Removes an outcome row by ID (minimum 2 rows enforced).
function removeOc(id) {
  if (ocCount() <= 2) { toast(t('min_2_outcomes')); return; }
  document.getElementById('row-' + id).remove();
  reindexOutcomes();
  updateOcControls();
}

// Collects non-empty trimmed values from all outcome inputs.
function getOcValues() {
  return [...document.querySelectorAll('#oc-list input')].map(i => i.value.trim()).filter(Boolean);
}

// Toggles the "save as template" input row visibility.
function toggleSaveRow() {
  const r = document.getElementById('save-row');
  r.classList.toggle('show');
  if (r.classList.contains('show')) document.getElementById('f-tmpl-name').focus();
}

// Updates the header badge to show LIVE, "offline", or "reconnecting...".
function updateStreamBadge() {
  const b = document.getElementById('stream-badge');
  if (!b) return;
  if (!_eventsubConnected) {
    b.textContent = t('reconnecting');
    b.className = 'pill pill-reconnecting';
  } else if (_streamData && (_streamData.Live || _streamData.live)) {
    b.innerHTML = '<b class="live-label">LIVE</b>';
    b.className = 'pill pill-live';
  } else {
    b.textContent = t('offline');
    b.className = 'pill pill-off';
  }
}

// Fetches stream status once via Wails binding.
async function loadStreamStatus() {
  try {
    _streamData = await window.go.server.Server.GetStreamStatus();
    updateStreamBadge();
  } catch (e) {
    if (isAuthError(e)) { handleAuthExpired(); return; }
  }
}

// --- Templates ---

// Formats seconds as "X min Y sec" using current language.
function fmtDur(sec) {
  const m = Math.floor(sec / 60), s = sec % 60;
  return s ? m + ' ' + t('dur_min') + ' ' + s + ' ' + t('dur_sec') : m + ' ' + t('dur_min');
}
// Escapes HTML special characters to prevent XSS in innerHTML.
function esc(s) {
  return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');
}

// Fetches templates from the server and renders the grid.
async function loadTemplates() {
  try {
    const list = await window.go.server.Server.GetTemplates();
    _templateCache = list || [];
    renderTemplates(_templateCache);
  } catch (_) {
    document.getElementById('tmpl-grid').innerHTML = '<div class="no-templates">' + esc(t('templates_load_error')) + '</div>';
  }
}

// Renders template cards into the grid. Disables "Run" buttons when a prediction is active.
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

// Saves the current form as a named template and refreshes the grid.
async function saveTemplate() {
  const name = document.getElementById('f-tmpl-name').value.trim();
  const title = document.getElementById('f-title').value.trim();
  const outcomes = getOcValues();
  const dur = (parseInt(document.getElementById('f-dur').value) || 2) * 60;
  if (!name) { toast(t('enter_template_name')); return; }
  if (!title) { toast(t('enter_question')); return; }
  if (outcomes.length < 2) { toast(t('need_2_outcomes')); return; }
  try {
    await window.go.server.Server.SaveTemplate(name, title, outcomes, dur);
    toast(t('template_saved') + ': ' + name, 'ok');
    document.getElementById('f-tmpl-name').value = '';
    document.getElementById('save-row').classList.remove('show');
    loadTemplates();
  } catch (e) { toast(t('error_prefix') + translateError(String(e))); }
}

// Deletes a template by index after confirmation.
function deleteTmpl(index) {
  showConfirm(t('delete_confirm'), async () => {
    try {
      await window.go.server.Server.DeleteTemplate(index);
      toast(t('template_deleted'), 'ok');
      loadTemplates();
    } catch (e) { toast(t('error_prefix') + translateError(String(e))); }
  });
}

// --- Active prediction card ---
let _predTimerInterval = null;
let _currentPredId = null;

// Renders the active prediction card (or hides it if p is null).
// Disables launch/template buttons while a prediction is active.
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

// Makes all outcome boxes the same width (based on the widest one).
function equalizeOutcomes() {
  const items = [...document.querySelectorAll('#pred-outcomes .oc')];
  if (items.length < 2) return;
  items.forEach(el => { el.style.flex = '0 0 max-content'; });
  const maxW = Math.max(...items.map(el => el.offsetWidth));
  items.forEach(el => { el.style.flex = ''; el.style.minWidth = maxW + 'px'; });
}

// Starts a 1s countdown timer. Hides lock button when time expires (Twitch auto-locks).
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

// --- API helpers ---

// Checks if an error string indicates an authentication failure.
function isAuthError(e) {
  return String(e).includes('err:not_authenticated');
}

// Fetches the active prediction once via Wails binding.
async function loadActivePrediction() {
  try {
    _activePrediction = await window.go.server.Server.GetActivePrediction();
    renderActive(_activePrediction);
  } catch (e) {
    if (isAuthError(e)) { handleAuthExpired(); return; }
  }
}

// Creates a prediction from the custom form fields.
async function launchCustom() {
  const title = document.getElementById('f-title').value.trim();
  const outcomes = getOcValues();
  const dur = (parseInt(document.getElementById('f-dur').value) || 2) * 60;
  if (!title) { toast(t('enter_question')); return; }
  if (outcomes.length < 2) { toast(t('need_2_outcomes')); return; }
  try {
    _activePrediction = await window.go.server.Server.LaunchPrediction(title, outcomes, dur);
    renderActive(_activePrediction);
    toast(t('prediction_launched'), 'ok');
  } catch (e) {
    if (isAuthError(e)) { handleAuthExpired(); return; }
    toast(t('launch_error') + translateError(String(e)));
  }
}

// Launches a prediction from a saved template by index.
async function startTmpl(index) {
  try {
    _activePrediction = await window.go.server.Server.StartTemplate(index);
    renderActive(_activePrediction);
    toast(t('prediction_launched'), 'ok');
  } catch (e) {
    if (isAuthError(e)) { handleAuthExpired(); return; }
    toast(t('error_prefix') + translateError(String(e)));
  }
}

// Locks a prediction (stops accepting bets).
async function lockPred(id) {
  if (_devMode) {
    const pred = _devMock || _activePrediction;
    if (pred) {
      const updated = Object.assign({}, pred, { status: 'LOCKED' });
      if (_devMock) _devMock = updated;
      else _activePrediction = updated;
      renderActive(updated);
    }
    devLog('dev: lock → LOCKED');
    return;
  }
  try {
    _activePrediction = await window.go.server.Server.LockPrediction(id);
    renderActive(_activePrediction);
  } catch (e) {
    if (isAuthError(e)) { handleAuthExpired(); return; }
    toast(t('error_prefix') + translateError(String(e)));
  }
}

// Shows a confirmation dialog before resolving a prediction with the chosen outcome.
function confirmResolve(id, outcome_id, title) {
  if (_devMode) {
    showConfirm(t('resolve_confirm', { title }), () => {
      _devMock = null;
      _activePrediction = null;
      renderActive(null);
      devLog('dev: resolve "' + title + '" → cleared');
    });
    return;
  }
  showConfirm(t('resolve_confirm', { title }), () => resolvePred(id, outcome_id));
}

// Resolves a prediction with the winning outcome and clears the active card.
async function resolvePred(id, outcome_id) {
  try {
    await window.go.server.Server.ResolvePrediction(id, outcome_id);
    _activePrediction = null;
    renderActive(null);
    toast(t('prediction_resolved'), 'ok');
  } catch (e) {
    if (isAuthError(e)) { handleAuthExpired(); return; }
    toast(t('error_prefix') + translateError(String(e)));
  }
}

// Cancels a prediction (refunds all points) after confirmation.
function cancelPred(id) {
  if (_devMode) {
    showConfirm(t('cancel_confirm'), () => {
      _devMock = null;
      _activePrediction = null;
      renderActive(null);
      devLog('dev: cancel → cleared');
    });
    return;
  }
  showConfirm(t('cancel_confirm'), async () => {
    try {
      await window.go.server.Server.CancelPrediction(id);
      _activePrediction = null;
      renderActive(null);
      toast(t('prediction_cancelled'), 'ok');
    } catch (e) {
      if (isAuthError(e)) { handleAuthExpired(); return; }
      toast(t('error_prefix') + translateError(String(e)));
    }
  });
}

// --- Dev mode (triple-click header to toggle, pauses EventSub rendering, allows mock data) ---
let _devClickCount = 0;
let _devClickTimer = null;

// Registers a triple-click listener on the header title to toggle dev mode.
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

// Toggles dev mode on/off: connects mock EventSub on localhost:8084, or resumes real one.
function toggleDevMode() {
  _devMode = !_devMode;
  if (_devMode) {
    let panel = document.getElementById('dev-panel');
    if (!panel) {
      panel = createDevPanel();
      document.querySelector('main').appendChild(panel);
    }
    panel.style.display = '';
    window.go.server.Server.ToggleDevEventSub(true).then(() => {
      devLog('Mock EventSub connected (localhost:8084)');
      devLog('Trigger: twitch-cli event trigger <event> -T websocket');
    }).catch(e => devLog('mock connect error: ' + e));
  } else {
    _devMock = null;
    const panel = document.getElementById('dev-panel');
    if (panel) panel.style.display = 'none';
    window.go.server.Server.ToggleDevEventSub(false).catch(() => {});
    loadActivePrediction();
    loadStreamStatus();
  }
}

// Appends a timestamped message to the dev panel log.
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

// Creates a dev panel outcome row with title, users, points inputs.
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

// Builds the dev panel DOM with mock prediction controls, mock stream toggle, and log.
function createDevPanel() {
  const panel = document.createElement('div');
  panel.id = 'dev-panel';
  panel.className = 'dev-panel';
  panel.innerHTML =
    '<div class="dev-hdr">' +
      '<span class="dev-title">⚙ DEV MODE — mock EventSub</span>' +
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

// Builds a mock prediction object from dev panel inputs and renders it.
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

// Populates dev panel inputs from the current active prediction.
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

// Applies mock stream status from dev panel inputs.
function devApplyStream() {
  const live = document.getElementById('dev-stream-live').checked;
  _streamData = { Live: live };
  updateStreamBadge();
  devLog('stream: ' + (live ? 'LIVE' : 'OFFLINE'));
}

// Delegated click: clicking an outcome box triggers resolve confirmation.
document.getElementById('pred-outcomes').addEventListener('click', function(e) {
  const card = e.target.closest('.oc-clickable');
  if (!card) return;
  confirmResolve(card.dataset.predId, card.dataset.outcomeId, card.dataset.outcomeTitle);
});

// Clamps duration input to 1–30 minutes on change.
document.getElementById('f-dur').addEventListener('change', function() {
  let v = parseInt(this.value);
  if (isNaN(v) || v < 1) this.value = 1;
  else if (v > 30) this.value = 30;
});

// --- Bootstrap ---
setLang(localStorage.getItem('lang') || 'ru');
init();
initDevTrigger();
if (window.runtime) {
  window.runtime.EventsOn('auth:complete', () => { location.reload(); });
  window.runtime.EventsOn('auth:error', () => {
    toast(t('auth_error') + t('err_network'));
    showAuthScreen();
  });
}
