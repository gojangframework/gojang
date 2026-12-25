(() => {
  function updateOperators(row) {
    const field = row.querySelector('[name="adv_field"]');
    const op = row.querySelector('[name="adv_op"]');
    const type = field.selectedOptions[0]?.dataset.type;
    for (const option of op.options) {
      option.hidden = option.dataset.types !== 'all' && !(option.dataset.types || '').split(' ').includes(type);
      option.disabled = option.hidden;
    }
    if (op.selectedOptions[0]?.disabled) op.value = 'eq';
    row.querySelector('[name="adv_value"]').readOnly = ['empty', 'not_empty'].includes(op.value);
  }
  function syncSelection() {
    const form = document.getElementById('workspace-batch');
    if (!form) return;
    const rows = [...document.querySelectorAll('[data-select-record]')];
    const count = rows.filter(row => row.checked).length;
    const allMatching = form.elements.bulk_scope?.value === 'all';
    const matchingCount = Number(form.dataset.matchingCount);
    const active = count > 0 || (allMatching && matchingCount > 0);
    form.classList.toggle('has-selection', active);
    form.querySelector('[data-selection-count]').textContent = allMatching ? 'All ' + matchingCount + ' matching' : count + ' selected';
    form.querySelector('[data-active-selection]').hidden = !active;
    form.querySelector('[data-selection-hint]').hidden = active;
    for (const button of form.querySelectorAll('[data-selection-action]')) {
      button.disabled = button.matches('[data-bulk-review]') && allMatching ? matchingCount === 0 : count === 0;
    }
    const all = document.querySelector('[data-select-page]');
    if (all) { all.checked = rows.length > 0 && count === rows.length; all.indeterminate = count > 0 && count < rows.length; }
    for (const el of form.querySelectorAll('[data-bulk-update]')) el.hidden = form.elements.action?.value !== 'update';
  }
  function clearSelection() {
    for (const row of document.querySelectorAll('[data-select-record]')) row.checked = false;
    const scope = document.getElementById('workspace-batch')?.elements.bulk_scope;
    if (scope) scope.value = 'selected';
    syncSelection();
  }
  document.addEventListener('change', event => {
    const el = event.target;
    if (el.matches('[data-select-page]')) for (const row of document.querySelectorAll('[data-select-record]')) row.checked = el.checked;
    if (el.matches('[data-select-page], [data-select-record], #workspace-batch select')) syncSelection();
    if (el.matches('[name="adv_field"],[name="adv_op"]') && el.closest('[data-condition]')) updateOperators(el.closest('[data-condition]'));
  });
  document.addEventListener('click', event => {
    const el = event.target.closest('button');
    if (!el) return;
    if (el.matches('[data-add-condition]')) {
      const form = el.closest('form'), list = form.querySelector('[data-conditions]');
      if (list.children.length < 20) {
        list.append(form.querySelector('template').content.cloneNode(true));
        updateOperators(list.lastElementChild);
        list.lastElementChild.querySelector('[name="adv_field"]').focus();
      }
    }
    if (el.matches('[data-remove-condition]')) {
      const row = el.closest('[data-condition]');
      const next = row.nextElementSibling || row.previousElementSibling;
      const add = row.closest('form').querySelector('[data-add-condition]');
      row.remove();
      (next?.querySelector('[name="adv_field"]') || add).focus();
    }
    if (el.matches('[data-column-move]')) {
      const row = el.closest('[data-field-choice]');
      const target = el.dataset.columnMove === 'up' ? row.previousElementSibling : row.nextElementSibling;
      if (target?.querySelector('input:checked')) {
        el.dataset.columnMove === 'up' ? target.before(row) : target.after(row);
        row.closest('form').requestSubmit();
      }
    }
    if (el.matches('[data-clear-selection]')) {
      clearSelection();
      (document.getElementById('workspace-batch')?.elements.bulk_scope || document.querySelector('[data-select-page]'))?.focus();
    }
    if (el.matches('[data-confirm-view]') && !window.confirm('Delete this saved view?')) event.preventDefault();
    if (el.matches('[data-download-errors]')) {
      const csv = 'Error\r\n' + [...document.querySelectorAll('#import-errors li')].map(li => '"' + li.textContent.replaceAll('"','""') + '"').join('\r\n');
      const url = URL.createObjectURL(new Blob([csv], {type:'text/csv;charset=utf-8'}));
      const link = document.createElement('a'); link.href = url; link.download = 'import-errors.csv'; link.click(); setTimeout(() => URL.revokeObjectURL(url),1000);
    }
  });
  document.addEventListener('click', event => {
    for (const panel of document.querySelectorAll('.workspace-data-control[open]')) {
      if (!panel.contains(event.target)) panel.open = false;
    }
  });
  document.addEventListener('keydown', event => {
    if (event.key !== 'Escape' || event.defaultPrevented || !(event.target instanceof Element)) return;
    const panel = event.target.closest('.workspace-data-control[open]');
    if (panel) {
      event.preventDefault();
      panel.open = false;
      panel.querySelector('summary').focus();
    }
  });
  function init() { for (const row of document.querySelectorAll('[data-conditions] [data-condition]')) updateOperators(row); clearSelection(); }
  document.addEventListener('DOMContentLoaded', init);
  document.addEventListener('htmx:after:swap', event => { if (event.detail.ctx?.target?.id === 'workspace-grid') init(); });
})();
