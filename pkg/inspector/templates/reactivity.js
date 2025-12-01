function pollMorph(id, url, className, interval = 1000) {
    const container = document.getElementById(id)
    if (!container) return

    setInterval(async () => {
        const res = await fetch(url)
        if (!res.ok) return
        const html = await res.text()

        Idiomorph.morph(container, html, {
            morphStyle: "outerHTML",
            head: { style: "morph" },
            callbacks: {
                beforeNodeAdded: (node) => {
                    if (node.id) {
                        node.classList.add(className)
                        setTimeout(() => node.classList.remove(className), interval / 3)
                    }

                    return true
                },
                beforeNodeMorphed: (oldNode, newNode) => {
                    if (oldNode.id !== newNode.id) {
                        oldNode.classList.add(className)
                        setTimeout(() => oldNode.classList.remove(className), interval / 3)
                    }

                    return true
                },
                beforeAttributeUpdated: (name, node, __) => {
                    if ((name == "class" || name == "open" || name == "close") && node.id) {
                        return false
                    }
                },
            },
        })
    }, interval)
}
