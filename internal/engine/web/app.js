const state = {
	game: null,
	currentStage: null,
	currentPuzzleIndex: 0,
	attemptCount: 0,
	stageStartTimeMs: Date.now(),
	slugToIdMap: {}, // maps urlSlug to stageId
};

const elements = {
	stageTitle: document.getElementById("stage-title"),
	mediaList: document.getElementById("media-list"),
	puzzleQuestion: document.getElementById("puzzle-question"),
	answerForm: document.getElementById("answer-form"),
	answerInput: document.getElementById("answer-input"),
	submitButton: document.getElementById("submit-button"),
	continueButton: document.getElementById("continue-button"),
	fileTools: document.getElementById("file-tools"),
	localFileInput: document.getElementById("local-file-input"),
	localFilePreview: document.getElementById("local-file-preview"),
	feedback: document.getElementById("feedback"),
};

init().catch((error) => {
	setFeedback(`Erro ao inicializar: ${error.message}`);
});

async function init() {
	state.game = await fetchJSON("/api/game");

	// Fetch metadata and build slug->ID map
	const metadata = await fetchJSON("/api/stages-metadata");
	metadata.forEach((item) => {
		state.slugToIdMap[item.urlSlug] = item.stageId;
	});

	// Setup hash routing
	setupRouting();

	elements.answerForm.addEventListener("submit", onSubmit);
	elements.continueButton.addEventListener("click", onContinueDisplayOnly);
	elements.localFileInput.addEventListener("change", onLocalFileSelected);
}

function setupRouting() {
	// Handle hash changes
	window.addEventListener("hashchange", onHashChange);

	// Initial load from hash or go to starting stage
	onHashChange();
}

async function onHashChange() {
	const hash = window.location.hash.slice(1); // Remove #
	if (!hash) {
		// No hash, go to starting stage
		const startSlug = getSlugByStageId(state.game.startingStageId);
		updateURL(startSlug);
		return;
	}

	// Try to load stage by slug
	const stageId = state.slugToIdMap[hash];
	if (stageId) {
		await loadStage(stageId);
	} else {
		// Invalid slug, reset to starting stage
		const startSlug = getSlugByStageId(state.game.startingStageId);
		updateURL(startSlug);
	}
}

function getSlugByStageId(stageId) {
	for (const [slug, id] of Object.entries(state.slugToIdMap)) {
		if (id === stageId) {
			return slug;
		}
	}
	return state.game.startingStageId;
}

function updateURL(slug) {
	window.location.hash = "#" + slug;
}

async function loadStage(stageId) {
	state.currentStage = await fetchJSON(`/api/stages/${encodeURIComponent(stageId)}`);
	state.currentPuzzleIndex = 0;
	state.attemptCount = 0;
	state.stageStartTimeMs = Date.now();

	// Update URL to match stage
	const slug = getSlugByStageId(stageId);
	if (window.location.hash !== "#" + slug) {
		window.location.hash = "#" + slug;
	}

	applyActions(state.currentStage.onEnterActions || []);
	renderCurrentView();
}

function renderCurrentView() {
	const stage = state.currentStage;

	// Update page title to stage title
	document.title = stage.title || state.game.title || "ARG Engine";

	const stageMedia = Array.isArray(stage.mediaReferences) ? stage.mediaReferences : [];

	if (stage.displayOnly) {
		elements.puzzleQuestion.classList.add("hidden");
		elements.answerForm.classList.add("hidden");
		elements.continueButton.classList.remove("hidden");
		elements.fileTools.classList.add("hidden");
		elements.puzzleQuestion.textContent = puzzle.question || "";
		elements.answerInput.value = "";
		elements.answerInput.focus();
		elements.localFileInput.value = "";
		elements.localFilePreview.textContent = "";
		setFeedback("");


		// Call renderMedia only once
		renderMedia(stageMedia);
		return;
	}

	const puzzle = stage.puzzles?.[state.currentPuzzleIndex];
	if (!puzzle) {
		finishStage();
		return;
	}

	elements.answerForm.classList.remove("hidden");
	elements.continueButton.classList.add("hidden");
	elements.puzzleQuestion.textContent = puzzle.question || "";
	elements.answerInput.value = "";
	elements.answerInput.focus();
	elements.localFileInput.value = "";
	elements.localFilePreview.textContent = "";
	setFeedback("");

	if (puzzle.type === "fileInteraction") {
		elements.fileTools.classList.remove("hidden");
	} else {
		elements.fileTools.classList.add("hidden");
	}

	const puzzleMedia = Array.isArray(puzzle.mediaReferences) ? puzzle.mediaReferences : [];

	// Call renderMedia only once with combined media
	renderMedia([...stageMedia, ...puzzleMedia]);
}

async function onSubmit(event) {
	event.preventDefault();

	const puzzle = state.currentStage.puzzles?.[state.currentPuzzleIndex];
	if (!puzzle) {
		return;
	}

	state.attemptCount += 1;
	const elapsedSeconds = Math.floor((Date.now() - state.stageStartTimeMs) / 1000);

	const payload = {
		stageId: state.currentStage.stageId,
		puzzleId: puzzle.puzzleId,
		answer: elements.answerInput.value,
		attemptNumber: state.attemptCount,
		elapsedSeconds,
	};

	const result = await postJSON("/api/validate", payload);
	applyActions(result.actions || []);

	if (result.result === "correct") {
		if (result.feedback) {
			setFeedback(result.feedback);
		}
		await advanceFlow(result.actions || []);
		return;
	}

	if (result.result === "partial") {
		if (result.partialAnswerMessage) {
			setFeedback(result.partialAnswerMessage);
		} else if (result.closeMessage) {
			setFeedback(result.closeMessage);
		} else if (result.feedback) {
			setFeedback(result.feedback);
		}
		return;
	}

	// result.result === "incorrect"
	if (result.feedback) {
		setFeedback(result.feedback);
	} else if (result.incorrectMessage) {
		setFeedback(result.incorrectMessage);
	}
}

async function onContinueDisplayOnly() {
	await finishStage();
}

async function advanceFlow(actions) {
	const actionLoadPuzzle = actions.find((action) => action.type === "loadPuzzle" && action.puzzleId);
	if (actionLoadPuzzle) {
		const nextIndex = state.currentStage.puzzles.findIndex((p) => p.puzzleId === actionLoadPuzzle.puzzleId);
		if (nextIndex >= 0) {
			state.currentPuzzleIndex = nextIndex;
			state.attemptCount = 0;
			renderCurrentView();
			return;
		}
	}

	const actionLoadStage = actions.find((action) => action.type === "loadStage" && action.stageId);
	if (actionLoadStage) {
		await loadStage(actionLoadStage.stageId);
		return;
	}

	const complete = actions.find((action) => action.type === "completeGame");
	if (complete) {
		elements.answerForm.classList.add("hidden");
		elements.continueButton.classList.add("hidden");
		elements.fileTools.classList.add("hidden");
		elements.puzzleQuestion.textContent = "Fim do jogo";
		setFeedback(complete.message || state.game.completionMessage || "Jogo concluido.");
		return;
	}

	state.currentPuzzleIndex += 1;
	state.attemptCount = 0;

	if (state.currentPuzzleIndex >= (state.currentStage.puzzles?.length || 0)) {
		await finishStage();
		return;
	}

	renderCurrentView();
}

async function finishStage() {
	const nextStageId = state.currentStage.nextStageId;
	if (nextStageId) {
		await loadStage(nextStageId);
		return;
	}

	elements.answerForm.classList.add("hidden");
	elements.continueButton.classList.add("hidden");
	elements.fileTools.classList.add("hidden");
	elements.puzzleQuestion.textContent = "Fim do jogo";
	setFeedback(state.game.completionMessage || "Jogo concluido.");
}

function applyActions(actions) {
	actions.forEach((action) => {
		if (action.type === "showMessage" && action.message) {
			setFeedback(action.message);
		}

		if (action.type === "openUrl" && action.url) {
			window.open(action.url, "_blank", "noopener,noreferrer");
		}
	});
}

async function renderMedia(items) {
	if (!elements.mediaList) {
		console.error("LOG ERROR: 'media-list' element not found");
		return;
	}

	elements.mediaList.innerHTML = "";
	if (!items || items.length === 0) {
		return;
	}

	const deduped = [...new Set(items)];
	for (const item of deduped) {
		const wrapper = document.createElement("div");
		wrapper.className = "media-item";

		const mediaPath = resolveMediaPath(item);
		const extension = item.split('.').pop().toLowerCase();

		try {
			if (['jpg', 'jpeg', 'png', 'gif', 'svg', 'webp'].includes(extension)) {
				const img = document.createElement("img");
				img.src = mediaPath;
				img.className = "media-image";
				img.alt = item;
				img.onerror = () => console.error(`LOG ERROR: Image failed to load -> ${item}`);
				wrapper.appendChild(img);
			}
			else if (['mp3', 'wav', 'ogg', 'm4a'].includes(extension)) {
				const audio = document.createElement("audio");
				audio.src = mediaPath;
				audio.controls = true;
				audio.className = "media-audio";
				audio.onerror = () => console.error(`LOG ERROR: Audio failed -> ${item}`);
				wrapper.appendChild(audio);
			}
			else if (mediaPath.startsWith("http") && !mediaPath.startsWith(window.location.origin)) {
				const iframe = document.createElement("iframe");
				iframe.src = mediaPath;
				iframe.className = "media-embed";
				wrapper.appendChild(iframe);
			}
			else {
				try {
					console.log(`LOG: Fetching content -> ${item}`);
					const response = await fetch(mediaPath);
					if (response.ok) {
						const contentType = response.headers.get("content-type") || "";

						// 1. Check if the server identifies it as an IMAGE
						if (contentType.startsWith("image/")) {
							const img = document.createElement("img");
							img.src = mediaPath;
							img.className = "media-image";
							img.alt = item;
							wrapper.appendChild(img);
						}
						// 2. Check if the server identifies it as AUDIO
						else if (contentType.startsWith("audio/")) {
							const audio = document.createElement("audio");
							audio.src = mediaPath;
							audio.controls = true;
							audio.className = "media-audio";
							wrapper.appendChild(audio);
						}
						// 3. Existing HTML logic
						else if (contentType.includes("text/html") || extension === 'html') {
							const content = await response.text();
							const pre = document.createElement("pre");
							pre.className = "html-content";
							pre.textContent = content;
							wrapper.appendChild(pre);
						}
						// 4. Default to Text
						else {
							const content = await response.text();
							const pre = document.createElement("pre");
							pre.className = "media-content";
							pre.textContent = content;
							wrapper.appendChild(pre);

							pre.addEventListener('contextmenu', (e) => {
								e.preventDefault();
								window.open(mediaPath, '_blank');
							});
						}
					} else {
						throw new Error(`Status ${response.status}`);
					}
				} catch (fetchError) {
					console.error(`LOG ERROR: Fetch failed for ${item} ->`, fetchError.message);
					const link = document.createElement("a");
					link.href = mediaPath;
					link.target = "_blank";
					link.rel = "noopener noreferrer";
					link.textContent = `${item} (click to open)`;
					wrapper.appendChild(link);
				}
			}
		} catch (err) {
			console.error(`LOG ERROR: Unexpected error for ${item} ->`, err);
		}
		elements.mediaList.appendChild(wrapper);
	}
	console.log("LOG: renderMedia finished");
}

function resolveMediaPath(value) {
	if (value.startsWith("http://") || value.startsWith("https://") || value.startsWith("/")) {
		return value;
	}

	return `/content/${value}`;
}

function setFeedback(message) {
	elements.feedback.textContent = message || "";
}

function onLocalFileSelected(event) {
	const file = event.target.files?.[0];
	if (!file) {
		elements.localFilePreview.textContent = "";
		return;
	}

	const reader = new FileReader();
	reader.onload = () => {
		const text = String(reader.result || "");
		const limited = text.slice(0, 2000);
		elements.localFilePreview.textContent = limited;
	};
	reader.onerror = () => {
		elements.localFilePreview.textContent = "Nao foi possivel ler o ficheiro.";
	};
	reader.readAsText(file);
}

async function fetchJSON(url) {
	const response = await fetch(url);
	if (!response.ok) {
		throw new Error(`HTTP ${response.status} for ${url}`);
	}

	return response.json();
}

async function postJSON(url, payload) {
	const response = await fetch(url, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(payload),
	});

	if (!response.ok) {
		throw new Error(`HTTP ${response.status} for ${url}`);
	}

	return response.json();
}