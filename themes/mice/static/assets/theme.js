// the themes of wlde and the look of nein.ar, the search key and the copy buttons
(() => {
	const themes = ["original-light", "new-light", "original-dark", "dark", "red-dark", "nein.ar"];
	const root = document.documentElement;
	const button = document.getElementById("theme-button");
	const name = () => root.dataset.theme || themes[0];
	const show = () => button.textContent = name();
	const next = () => {
		root.dataset.theme = themes[(themes.indexOf(name()) + 1) % themes.length];
		try { localStorage.setItem("mice-theme", root.dataset.theme); } catch (e) {}
		show();
	};
	button.addEventListener("click", next);
	button.hidden = false;
	show();

	document.addEventListener("keydown", e => {
		if (e.ctrlKey || e.altKey || e.metaKey || /^(INPUT|SELECT|TEXTAREA)$/.test(document.activeElement.tagName)) return;
		if (e.key.toLowerCase() === "c") next();
		if (e.key === "?") document.getElementById("keys").togglePopover();
		if (e.key === "/") {
			e.preventDefault();
			document.querySelector('.search-section input[type="text"]').focus();
		}
	});

	for (const copy of document.querySelectorAll("[data-copy]")) {
		copy.hidden = !navigator.clipboard;
		copy.addEventListener("click", () => navigator.clipboard.writeText(copy.previousElementSibling.textContent)
			.then(() => copy.textContent = "copied", () => copy.textContent = "not copied"));
	}
})();
