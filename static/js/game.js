// Live countdowns: <span data-left="120">2 min</span>. Works from the seconds
// the server sent, so a wrong clock on the visitor's side does not matter.
// With data-reload the page reloads when time is up, unless someone is typing.
(() => {
	const start = Date.now();
	const clocks = [...document.querySelectorAll("[data-left]")];
	if (!clocks.length) return;
	const pad = (n) => String(n).padStart(2, "0");
	const typing = () => {
		const el = document.activeElement;
		return el && /^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName) && el.value;
	};
	const tick = () => {
		const passed = Math.floor((Date.now() - start) / 1000);
		for (const el of clocks) {
			const left = Math.max(0, Number(el.dataset.left) - passed);
			const h = Math.floor(left / 3600);
			const rest = `${pad(Math.floor((left % 3600) / 60))}:${pad(left % 60)}`;
			el.textContent = h ? `${h}:${rest}` : rest;
			if (!left && "reload" in el.dataset && !typing()) {
				clearInterval(timer);
				location.reload();
				return;
			}
		}
	};
	const timer = setInterval(tick, 1000);
	tick();
})();
