async function j(url, opts) {
  const r = await fetch(url, opts);
  if (!r.ok) throw new Error(await r.text());
  return r.json();
}

async function refresh() {
  const h = await j('/api/health');
  const st = await j('/api/stats');
  const tokens = await j('/api/tokens');
  document.getElementById('health').textContent =
    `健康=${h.ok} 活跃=${h.active} 监听=${h.watchers} 签发=${st.issued} 消费=${st.consumed}`;
  document.getElementById('tokens').textContent = JSON.stringify(tokens, null, 2);
}

document.getElementById('refresh').onclick = refresh;

document.getElementById('issue').onclick = async () => {
  const out = await j('/api/issue', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      subject: document.getElementById('subject').value,
      issuer: document.getElementById('issuer').value,
      holder: document.getElementById('holder').value,
      payload: document.getElementById('payload').value,
      ttl_sec: Number(document.getElementById('ttl').value || 300)
    })
  });
  document.getElementById('issue-out').textContent = JSON.stringify(out, null, 2);
  if (out.token) {
    document.getElementById('token-id').value = out.token.id;
    document.getElementById('secret').value = out.secret;
  }
  await refresh();
};

document.getElementById('consume').onclick = async () => {
  const out = await j('/api/consume', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      id: document.getElementById('token-id').value,
      secret: document.getElementById('secret').value,
      consumer: document.getElementById('consumer').value
    })
  });
  document.getElementById('action-out').textContent = JSON.stringify(out, null, 2);
  await refresh();
};

document.getElementById('renew').onclick = async () => {
  const out = await j('/api/renew', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      id: document.getElementById('token-id').value,
      secret: document.getElementById('secret').value,
      ttl_sec: Number(document.getElementById('ttl').value || 300)
    })
  });
  document.getElementById('action-out').textContent = JSON.stringify(out, null, 2);
  await refresh();
};

document.getElementById('revoke').onclick = async () => {
  const out = await j('/api/revoke', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      id: document.getElementById('token-id').value,
      reason: 'manual',
      actor: document.getElementById('consumer').value || 'web'
    })
  });
  document.getElementById('action-out').textContent = JSON.stringify(out, null, 2);
  await refresh();
};

refresh();
