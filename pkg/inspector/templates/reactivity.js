function pollMorph(id, url, className, interval = 1000) {
	const container = document.getElementById(id);
	if (!container) return;

	const transition = (node) => {
		node.classList.add(className);
		setTimeout(() => node.classList.remove(className), interval / 3);
	};

	setInterval(async () => {
		const res = await fetch(url);
		if (!res.ok) return;
		const html = await res.text();

		Idiomorph.morph(container, html, {
			morphStyle: "outerHTML",
			head: { style: "morph" },
			callbacks: {
				beforeNodeAdded: (node) => {
					if (node.id) transition(node);
					return true;
				},
				beforeNodeMorphed: (oldNode, newNode) => {
					if (oldNode.id !== newNode.id) transition(oldNode);
					return true;
				},
				beforeAttributeUpdated: (name, node, __) => {
					if (["class", "open", "close"].includes(name) && node.id) {
						return false;
					}
				},
			},
		});
	}, interval);
}
