function getTheme() {
	const match = document.cookie.match(/(?:^|; )theme=([^;]*)/);
	return match ? match[1] : "light";
}

function toggleTheme() {
	const isDark = getTheme() === "dark";
	const newTheme = isDark ? "light" : "dark";

	document.cookie = "theme=" + newTheme + ";path=/;max-age=31536000";
	location.reload();
}

if (getTheme() === "dark") {
	document.documentElement.setAttribute("data-theme", "dark");
}
