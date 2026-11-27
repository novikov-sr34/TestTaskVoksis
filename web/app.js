const list = document.querySelector('#file-list');
const selected = new Set();
const status = (id, message, kind = '') => { const el = document.querySelector(id); el.textContent = message; el.className = `status ${kind}`; };
const size = bytes => bytes < 1024 ? `${bytes} Б` : bytes < 1048576 ? `${(bytes / 1024).toFixed(1)} КиБ` : `${(bytes / 1048576).toFixed(1)} МиБ`;
function updateSelection() {
  document.querySelector('#selected-count').textContent = `Выбрано: ${selected.size}`;
  document.querySelector('#delete').disabled = selected.size === 0;
  const boxes = [...list.querySelectorAll('input[type=checkbox]')];
  document.querySelector('#select-all').checked = boxes.length > 0 && boxes.every(box => box.checked);
}
async function refresh() {
  status('#list-status', 'Загружаем список…');
  try {
    const response = await fetch('/api/files');
    if (!response.ok) throw new Error('Не удалось получить список файлов');
    const files = await response.json(); list.replaceChildren(); selected.clear();
    for (const file of files) {
      const row = document.createElement('tr'); const checkboxCell = row.insertCell();
      const checkbox = document.createElement('input'); checkbox.type = 'checkbox'; checkbox.setAttribute('aria-label', `Выбрать ${file.fileName}`);
      checkbox.addEventListener('change', () => { checkbox.checked ? selected.add(file.id) : selected.delete(file.id); updateSelection(); }); checkboxCell.append(checkbox);
      const name = row.insertCell(); name.className = 'filename'; name.textContent = file.fileName;
      row.insertCell().textContent = size(file.fileSize);
      row.insertCell().textContent = new Date(file.uploadDate).toLocaleString('ru-RU');
      row.insertCell().textContent = file.mimeType;
      const action = row.insertCell(); const link = document.createElement('a'); link.className = 'download'; link.href = `/api/files/${file.id}/download`; link.textContent = 'Скачать'; action.append(link); list.append(row);
    }
    document.querySelector('#empty').hidden = files.length > 0;
    document.querySelector('#count').textContent = `${files.length} файлов`; updateSelection(); status('#list-status', '');
  } catch (error) { status('#list-status', error.message, 'error'); }
}
document.querySelector('#refresh').addEventListener('click', refresh);
document.querySelector('#select-all').addEventListener('change', event => { for (const box of list.querySelectorAll('input[type=checkbox]')) { box.checked = event.target.checked; box.dispatchEvent(new Event('change')); } });
document.querySelector('#files').addEventListener('change', event => { const files = event.target.files; document.querySelector('#chosen').textContent = files.length ? `${files.length} файл(ов) выбрано` : 'Файлы не выбраны'; });
document.querySelector('#upload-form').addEventListener('submit', async event => {
  event.preventDefault(); const input = document.querySelector('#files'); if (!input.files.length) return;
  const button = document.querySelector('#upload-button'); button.disabled = true; status('#upload-status', 'Загружаем…');
  try { const data = new FormData(); for (const file of input.files) data.append('files', file);
    const response = await fetch('/api/files', { method: 'POST', body: data }); const result = await response.json();
    if (!response.ok) throw new Error(result.error || 'Ошибка загрузки');
    input.value = ''; document.querySelector('#chosen').textContent = 'Файлы не выбраны'; status('#upload-status', `Загружено: ${result.length}`, 'success'); await refresh();
  } catch (error) { status('#upload-status', error.message, 'error'); } finally { button.disabled = false; }
});
document.querySelector('#delete').addEventListener('click', async () => {
  if (!selected.size || !confirm(`Удалить выбранные файлы (${selected.size})?`)) return;
  const button = document.querySelector('#delete'); button.disabled = true;
  try { const response = await fetch('/api/files', { method: 'DELETE', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify([...selected]) });
    const result = await response.json(); if (!response.ok) throw new Error(result.error || 'Ошибка удаления');
    const failures = result.filter(item => item.error); await refresh();
    status('#list-status', failures.length ? `Не удалены ID: ${failures.map(item => `${item.id} (${item.error})`).join(', ')}` : `Удалено: ${result.length}`, failures.length ? 'error' : 'success');
  } catch (error) { status('#list-status', error.message, 'error'); } finally { updateSelection(); }
});
refresh();
