function formatDate(date) {
  return new Date(date).toLocaleDateString('zh-CN');
}

function debounce(fn, delay = 300) {
  let timer;
  return (...args) => {
    clearTimeout(timer);
    timer = setTimeout(() => fn(...args), delay);
  };
}

function  {
  return document.querySelector(selector);
}

export { formatDate, debounce, $ };