const API = location.origin;

// --------- State ----------
let BOARD_ID = null;
let TODO_COLUMN_ID = null;
let snapshot = null;

// --------- Elements ----------
const boardEl         = document.getElementById('board');
const boardTitleEl    = document.getElementById('boardTitle');
const btnAddHeader    = document.getElementById('btnAddHeader');

const drawerWrap      = document.getElementById('drawerWrap');
const drawerBackdrop  = document.getElementById('drawerBackdrop');
const drawer          = document.getElementById('drawer');
const btnMenu         = document.getElementById('btnMenu');
const btnCloseDrawer  = document.getElementById('btnCloseDrawer');
const btnNewBoard     = document.getElementById('btnNewBoard');
const boardsListEl    = document.getElementById('boardsList');

const addModal        = document.getElementById('addModal');
const inputTitle      = document.getElementById('taskTitle');
const inputDesc       = document.getElementById('taskDesc');
const btnCancel       = document.getElementById('btnCancel');
const btnCreate       = document.getElementById('btnCreate');

const boardModal      = document.getElementById('boardModal');
const boardNameInput  = document.getElementById('boardName');
const btnBoardCancel  = document.getElementById('btnBoardCancel');
const btnBoardCreate  = document.getElementById('btnBoardCreate');

// --------- Init ----------
init();

async function init() {
  await loadBoards();     // drawer listesi ve BOARD_ID selection
  await load();           // snapshot
}

// --------- Board Resolve & Switch ----------
function getQueryBoardId() {
  const m = location.search.match(/[?&]board=(\d+)/);
  return m ? Number(m[1]) : null;
}
function setQueryBoardId(id) {
  const url = new URL(location.href);
  url.searchParams.set('board', String(id));
  history.replaceState(null, '', url.toString());
}

async function resolveBoardId() {
  const q = getQueryBoardId();
  if (q) { BOARD_ID = q; return BOARD_ID; }
  const saved = Number(localStorage.getItem('boardId') || 0);
  if (saved) { BOARD_ID = saved; setQueryBoardId(saved); return saved; }
  const list = await apiListBoards();
  if (!list.length) throw new Error('Kayıtlı board yok');
  BOARD_ID = normalizeId(list[0]);
  setQueryBoardId(BOARD_ID);
  localStorage.setItem('boardId', String(BOARD_ID));
  return BOARD_ID;
}
function setCurrentBoard(id) {
  BOARD_ID = id;
  localStorage.setItem('boardId', String(id));
  setQueryBoardId(id);
}

// --------- Load Boards into Drawer ----------
async function loadBoards() {
  const boards = await apiListBoards();
  const current = getQueryBoardId() || Number(localStorage.getItem('boardId') || 0) || (boards[0] ? normalizeId(boards[0]) : 0);
  if (current) setCurrentBoard(current);

  boardsListEl.innerHTML = '';
  boards.forEach(b => {
    const id = normalizeId(b);
    const item = document.createElement('div');
    item.className = 'board-item' + (id === BOARD_ID ? ' active' : '');
    item.innerHTML = `<span>${b.Name || b.name || ('Board #' + id)}</span>`;
    item.addEventListener('click', async () => {
      closeDrawer();
      if (id === BOARD_ID) return;
      setCurrentBoard(id);
      await load();
      await loadBoards(); // aktif class'ı güncelle
    });
    boardsListEl.appendChild(item);
  });
}

// --------- Drawer Toggle (animated) ----------
btnMenu.addEventListener('click', openDrawer);
btnCloseDrawer.addEventListener('click', closeDrawer);
drawerBackdrop.addEventListener('click', closeDrawer);

function openDrawer() {
  drawerWrap.classList.add('open');
  // küçük reflow ile transition tetiklenir
  requestAnimationFrame(() => {
    drawer.classList.add('open');
    drawerWrap.setAttribute('aria-hidden', 'false');
  });
}
function closeDrawer() {
  drawer.classList.remove('open');
  drawerWrap.setAttribute('aria-hidden', 'true');
  // çekilme animasyonu bitince opacity'yi kapat
  setTimeout(() => { drawerWrap.classList.remove('open'); }, 250);
}

// --------- Create Board Modal ----------
btnNewBoard.addEventListener('click', () => openBoardModal());
btnBoardCancel.addEventListener('click', closeBoardModal);
boardModal.addEventListener('click', (e) => { if (e.target === boardModal) closeBoardModal(); });

btnBoardCreate.addEventListener('click', async () => {
  const name = (boardNameInput.value || '').trim();
  if (!name) { boardNameInput.focus(); return; }
  btnBoardCreate.disabled = true;
  try {
    const created = await apiCreateBoard(name);
    const newId = normalizeId(created);
    setCurrentBoard(newId);
    closeBoardModal();
    closeDrawer();
    await loadBoards();
    await load();
  } catch (e) {
    alert('Board oluşturulamadı');
  } finally {
    btnBoardCreate.disabled = false;
  }
});

function openBoardModal() { boardModal.classList.add('open'); setTimeout(() => boardNameInput.focus(), 0); }
function closeBoardModal() { boardModal.classList.remove('open'); boardNameInput.value = ''; }

// --------- Snapshot Load ----------
async function load() {
  const id = await resolveBoardId();

  // snapshot
  const res = await fetch(`${API}/boards/${id}/snapshot`);
  if (!res.ok) {
    boardEl.innerHTML = `<div class="muted">Snapshot yüklenemedi: ${res.status}</div>`;
    return;
  }
  snapshot = await res.json();

  boardTitleEl.textContent = snapshot.board?.Name || 'Kanban';

  // TODO sütunu
  const todoCol = (snapshot.columns || []).find(c => c.Key === 'TODO' || c.key === 'TODO');
  TODO_COLUMN_ID = todoCol ? normalizeId(todoCol) : null;

  render(snapshot);
}

// --------- Render ----------
function render(snap) {
  boardEl.innerHTML = '';
  (snap.columns || []).forEach(col => {
    const colEl = document.createElement('section');
    colEl.className = 'column';
    colEl.dataset.colId = normalizeId(col);

    const header = document.createElement('header');
    const name = document.createElement('span');
    name.className = 'name';
    name.textContent = col.Name;
    const count = document.createElement('span');
    count.className = 'count';
    const tasks = (snap.tasksByColumn?.[normalizeId(col)] || []);
    count.textContent = tasks.length;
    header.appendChild(name);
    header.appendChild(count);

    const list = document.createElement('div');
    list.className = 'list';
    list.dataset.colId = normalizeId(col);

    // DnD
    list.addEventListener('dragover', e => { e.preventDefault(); list.classList.add('drop-hover'); });
    list.addEventListener('dragleave', () => list.classList.remove('drop-hover'));
    list.addEventListener('drop', async e => {
      e.preventDefault(); list.classList.remove('drop-hover');
      const taskId = Number(e.dataTransfer.getData('text/plain')); if (!taskId) return;
      const beforeElem = getBeforeElement(list, e.clientY);
      const targetColumnId = Number(list.dataset.colId);
      let payload = { targetColumnId };
      if (beforeElem) payload.beforeTaskId = Number(beforeElem.dataset.taskId);

      const resp = await fetch(`${API}/tasks/${taskId}/move`, {
        method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload)
      });
      if (!resp.ok) { const err = await safeJson(resp); alert(`Taşıma hatası: ${resp.status} ${err?.error ?? ''}`); return; }
      await load();
    });

    (tasks || []).forEach(t => list.appendChild(renderCard(t)));

    colEl.appendChild(header);
    colEl.appendChild(list);
    boardEl.appendChild(colEl);
  });
}

function renderCard(t) {
  const card = document.createElement('div');
  card.className = 'card';
  card.draggable = true;
  card.dataset.taskId = t.ID;

  const title = document.createElement('span');
  title.className = 'title';
  title.textContent = t.Title || '(untitled)';
  card.appendChild(title);

  const desc = document.createElement('div');
  desc.className = 'desc';
  desc.textContent = (t.Description || '').trim() || 'Açıklama yok';
  card.appendChild(desc);

  const del = document.createElement('button');
  del.className = 'delete';
  del.title = 'Sil';
  del.innerHTML = '×';
  del.addEventListener('click', async (e) => {
    e.stopPropagation();
    if (!confirm('Bu görevi silmek istiyor musun?')) return;
    try { await apiDeleteTask(t.ID); await load(); } catch { alert('Silme başarısız'); }
  });
  card.appendChild(del);

  // click: description toggle (drag'la çakışmasın)
  let dragging = false;
  card.addEventListener('dragstart', e => {
    dragging = true;
    card.classList.add('dragging');
    e.dataTransfer.setData('text/plain', String(t.ID));
    e.dataTransfer.effectAllowed = 'move';
  });
  card.addEventListener('dragend', () => { card.classList.remove('dragging'); setTimeout(()=>dragging=false,0); });
  card.addEventListener('click', (e) => {
    if (dragging) return;
    if (e.target.closest('.delete')) return;
    desc.style.display = (desc.style.display === 'none') ? 'block' : 'none';
  });

  return card;
}

// DnD yardımcı
function getBeforeElement(container, mouseY) {
  const cards = [...container.querySelectorAll('.card:not(.dragging)')];
  let closest = { offset: Number.NEGATIVE_INFINITY, element: null };
  for (const el of cards) {
    const box = el.getBoundingClientRect();
    const offset = mouseY - (box.top + box.height / 2);
    if (offset < 0 && offset > closest.offset) closest = { offset, element: el };
  }
  return closest.element;
}

// --------- Task Create Modal (header +) ----------
btnAddHeader.addEventListener('click', () => openTaskModal());
btnCancel.addEventListener('click', closeTaskModal);
addModal.addEventListener('click', (e) => { if (e.target === addModal) closeTaskModal(); });

btnCreate.addEventListener('click', async () => {
  const title = inputTitle.value.trim();
  const description = inputDesc.value.trim();
  if (!title) { inputTitle.focus(); return; }
  if (!TODO_COLUMN_ID) { alert('TODO sütunu bulunamadı'); return; }
  btnCreate.disabled = true;
  try {
    await apiCreateTask(TODO_COLUMN_ID, title, description);
    inputTitle.value = ''; inputDesc.value = '';
    closeTaskModal();
    await load();
  } catch {
    alert('Görev eklenemedi');
  } finally {
    btnCreate.disabled = false;
  }
});

function openTaskModal() { addModal.classList.add('open'); setTimeout(()=> inputTitle.focus(), 0); }
function closeTaskModal() { addModal.classList.remove('open'); }

// --------- API helpers ----------
async function apiListBoards() {
  const res = await fetch(`${API}/board`);
  if (!res.ok) return [];
  return res.json();
}
async function apiCreateBoard(name) {
  const res = await fetch(`${API}/board`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name })
  });
  if (!res.ok) throw new Error('create board failed');
  return res.json();
}
async function apiCreateTask(columnId, title, description) {
  const res = await fetch(`${API}/tasks`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ columnId, title, description })
  });
  if (!res.ok) throw new Error('create task failed');
  return res.json();
}
async function apiDeleteTask(taskId) {
  const res = await fetch(`${API}/tasks/${taskId}`, { method: 'DELETE' });
  if (!res.ok) throw new Error('delete failed');
}

function normalizeId(obj) {
  return obj.ID || obj.Id || obj.id;
}

async function safeJson(resp) {
  try { return await resp.json(); } catch { return null; }
}
