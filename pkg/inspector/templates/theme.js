getTheme = () => {
    const match = document.cookie.match(/(?:^|; )theme=([^;]*)/)
    return match ? match[1] : "light"
}
if (getTheme() === "dark") {
    document.documentElement.setAttribute("data-theme", "dark")
}
toggleTheme = () => {
    const isDark = getTheme() === "dark"
    const newTheme = isDark ? "light" : "dark"
    document.cookie = "theme=" + newTheme + ";path=/;max-age=31536000"
    location.reload()
}
