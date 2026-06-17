document.addEventListener('DOMContentLoaded', () => {
  const app = document.getElementById('app');
  app.innerHTML = '<div class="card"><h2>Hello Gitua!</h2><p>Demo</p></div>';
  loadData();
});

async function loadData() {
  try {
    const res = await fetch('/api/status');
    console.log('Status:', await res.json());
  } catch (e) {
    console.warn('Demo mode');
  }
}
