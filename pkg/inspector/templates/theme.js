function getThemeCookie() {
    var match = document.cookie.match(/(?:^|; )theme=([^;]*)/)
    return match ? match[1] : "light"
}

if (getThemeCookie() === "dark") {
    document.documentElement.setAttribute("data-theme", "dark")
}

function toggleTheme() {
    var isDark = getThemeCookie() === "dark"
    var newTheme = isDark ? "light" : "dark"
    document.cookie = "theme=" + newTheme + ";path=/;max-age=31536000"
    location.reload()
}
