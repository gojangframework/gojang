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
    form.querySelector('[data-selection-count]').textContent = count + ' selected';
    for (const button of form.querySelectorAll('[data-selection-action]')) button.disabled = count === 0 && !(button.matches("[data-bulk-review]") && form.elements.bulk_scope?.value === "all");
    const all = document.querySelector('[data-select-page]');
    if (all) { all.checked = rows.length > 0 && count === rows.length; all.indeterminate = count > 0 && count < rows.length; }
    for (const el of form.querySelectorAll('[data-bulk-update]')) el.hidden = form.elements.action?.value !== 'update';
  }
  function clearSelection() {
    for (const row of document.querySelectorAll('[data-select-record]')) row.checked = false;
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
      if (list.children.length < 20) { list.append(form.querySelector('template').content.cloneNode(true)); updateOperators(list.lastElementChild); }
    }
    if (el.matches('[data-remove-condition]')) el.closest('[data-condition]').remove();
    if (el.matches('[data-column-move]')) {
      const row = el.closest('[data-field-choice]');
      const target = el.dataset.columnMove === 'up' ? row.previousElementSibling : row.nextElementSibling;
      if (target?.querySelector('input:checked')) {
        el.dataset.columnMove === 'up' ? target.before(row) : target.after(row);
        row.closest('form').requestSubmit();
      }
    }
    if (el.matches('[data-clear-selection]')) clearSelection();
    if (el.matches('[data-confirm-view]') && !window.confirm('Delete this saved view?')) event.preventDefault();
    if (el.matches('[data-download-errors]')) {
      const csv = 'Error\r\n' + [...document.querySelectorAll('#import-errors li')].map(li => '"' + li.textContent.replaceAll('"','""') + '"').join('\r\n');
      const url = URL.createObjectURL(new Blob([csv], {type:'text/csv;charset=utf-8'}));
      const link = document.createElement('a'); link.href = url; link.download = 'import-errors.csv'; link.click(); setTimeout(() => URL.revokeObjectURL(url),1000);
    }
  });
  function init() { for (const row of document.querySelectorAll('[data-conditions] [data-condition]')) updateOperators(row); clearSelection(); }
  document.addEventListener('DOMContentLoaded', init);
  document.addEventListener('htmx:after:swap', event => { if (event.detail.ctx?.target?.id === 'workspace-grid') init(); });
})();
