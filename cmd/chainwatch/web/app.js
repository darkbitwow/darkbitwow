(function () {
  const tbody = document.getElementById('tbody');
  function render(data) {
    const status = data.status || [];
    if (status.length === 0) {
      tbody.innerHTML = '<tr><td colspan="6">No chains</td></tr>';
      return;
    }
    tbody.innerHTML = status.map(function (s) {
      const statusClass = s.healthy ? 'ok' : 'err';
      const statusText = s.healthy ? 'OK' : 'FAIL';
      const heightSlot = s.block_height ? s.block_height : (s.slot || '—');
      return '<tr>' +
        '<td>' + escapeHtml(s.chain_name) + '</td>' +
        '<td>' + escapeHtml(s.type) + '</td>' +
        '<td class="' + statusClass + '">' + statusText + '</td>' +
        '<td>' + (s.latency_ms != null ? s.latency_ms : '—') + '</td>' +
        '<td>' + heightSlot + '</td>' +
        '<td>' + (s.peer_count != null ? s.peer_count : '—') + '</td>' +
        '</tr>';
    }).join('');
  }
  function escapeHtml(s) {
    if (s == null) return '';
    var div = document.createElement('div');
    div.textContent = s;
    return div.innerHTML;
  }
  function fetchStatus() {
    fetch('/v1/status')
      .then(function (r) { return r.json(); })
      .then(render)
      .catch(function () {
        tbody.innerHTML = '<tr><td colspan="6">Failed to load status</td></tr>';
      });
  }
  fetchStatus();
  setInterval(fetchStatus, 10000);
})();
