// The console SSE library forces its returned URL to HTTPS. This lab serves
// plain HTTP on loopback; adapt only our own debug route, never a cloud URL.
const nativeFetch = window.fetch.bind(window);
window.fetch = (input, init) => {
  const url = new URL(input instanceof Request ? input.url : String(input), location.href);
  if (location.protocol === 'http:' && ['127.0.0.1', 'localhost', '[::1]'].includes(location.hostname)
    && url.protocol === 'https:' && url.host === location.host
    && url.pathname === '/api/console/debug') {
    url.protocol = 'http:';
    return nativeFetch(input instanceof Request ? new Request(url, input) : url, init);
  }
  return nativeFetch(input, init);
};
