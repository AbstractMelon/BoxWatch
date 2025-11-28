<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import {
		api,
		type Event as EventType,
		type MatchWithDetails,
		type Judge,
		type JudgeScore,
		createWebSocket,
		type WSMessage
	} from '$lib/api';
	import { Gavel, CheckCircle, User, Plus, Trash2, LogIn } from 'lucide-svelte';

	let events = $state<EventType[]>([]);
	let selectedEventId = $state('');
	let matches = $state<MatchWithDetails[]>([]);
	let currentMatch = $state<MatchWithDetails | null>(null);
	let judges = $state<Judge[]>([]);
	let scores = $state<JudgeScore[]>([]);
	let loading = $state(true);

	// Judge login
	let loggedInJudge = $state<Judge | null>(null);
	let judgeCode = $state('');
	let loginError = $state('');

	// Score input
	let myScore = $state({
		bot1_damage: 0,
		bot1_aggression: 0,
		bot1_control: 0,
		bot2_damage: 0,
		bot2_aggression: 0,
		bot2_control: 0
	});

	// Add judge modal
	let showAddJudgeModal = $state(false);
	let newJudgeName = $state('');

	const inProgressMatches = $derived(matches.filter((m) => m.status === 'in_progress'));
	const scoredByMe = $derived(
		scores.find((s) => s.judge_id === loggedInJudge?.id && s.match_id === currentMatch?.id)
	);

	onMount(() => {
		const urlEventId = $page.url.searchParams.get('event');
		const savedJudgeId = localStorage.getItem('judgeId');

		(async () => {
			try {
				events = await api.getEvents();
				if (urlEventId) {
					selectedEventId = urlEventId;
				} else if (events.length > 0) {
					const activeEvent = events.find((e) => e.status === 'active');
					selectedEventId = activeEvent?.id || events[0].id;
				}

				if (selectedEventId) {
					await loadData();
				}

				if (savedJudgeId) {
					const judge = judges.find((j) => j.id === savedJudgeId);
					if (judge) loggedInJudge = judge;
				}
			} catch (err) {
				console.error('Failed to load:', err);
			} finally {
				loading = false;
			}
		})();

		const ws = createWebSocket((msg: WSMessage) => {
			if (msg.type === 'match_update') {
				loadData();
			}
		});

		return () => ws.close();
	});

	async function loadData() {
		if (!selectedEventId) return;
		try {
			const [matchesData, judgesData] = await Promise.all([
				api.getMatches({ eventId: selectedEventId }),
				api.getJudges(selectedEventId)
			]);
			matches = matchesData;
			judges = judgesData;

			// Auto-select in-progress match
			if (!currentMatch && inProgressMatches.length > 0) {
				await selectMatch(inProgressMatches[0]);
			}
		} catch (err) {
			console.error('Failed to load data:', err);
		}
	}

	async function selectMatch(match: MatchWithDetails) {
		currentMatch = match;
		try {
			scores = await api.getMatchScores(match.id);

			// Reset score input
			myScore = {
				bot1_damage: 0,
				bot1_aggression: 0,
				bot1_control: 0,
				bot2_damage: 0,
				bot2_aggression: 0,
				bot2_control: 0
			};

			// Load existing score if already scored
			if (loggedInJudge) {
				const existing = scores.find((s) => s.judge_id === loggedInJudge?.id);
				if (existing) {
					myScore = {
						bot1_damage: existing.bot1_damage,
						bot1_aggression: existing.bot1_aggression,
						bot1_control: existing.bot1_control,
						bot2_damage: existing.bot2_damage,
						bot2_aggression: existing.bot2_aggression,
						bot2_control: existing.bot2_control
					};
				}
			}
		} catch (err) {
			console.error('Failed to load scores:', err);
		}
	}

	async function handleEventChange() {
		loading = true;
		currentMatch = null;
		scores = [];
		await loadData();
		loading = false;
	}

	async function handleJudgeLogin() {
		loginError = '';
		try {
			// Judge login by finding judge with matching pin in current event
			const judge = judges.find((j) => j.pin === judgeCode);
			if (!judge) throw new Error('Invalid judge code');
			loggedInJudge = judge;
			localStorage.setItem('judgeId', judge.id);
			judgeCode = '';
		} catch (err) {
			loginError = 'Invalid judge code';
		}
	}

	function handleJudgeLogout() {
		loggedInJudge = null;
		localStorage.removeItem('judgeId');
	}

	async function addJudge() {
		if (!selectedEventId || !newJudgeName.trim()) return;
		try {
			const judge = await api.createJudge({
				event_id: selectedEventId,
				name: newJudgeName.trim()
			});
			judges = [...judges, judge];
			showAddJudgeModal = false;
			newJudgeName = '';
			alert(`Judge added! PIN: ${judge.pin}`);
		} catch (err) {
			console.error('Failed to add judge:', err);
		}
	}

	async function deleteJudge(judge: Judge) {
		if (!confirm(`Remove judge "${judge.name}"?`)) return;
		try {
			await api.deleteJudge(judge.id);
			judges = judges.filter((j) => j.id !== judge.id);
		} catch (err) {
			console.error('Failed to delete judge:', err);
		}
	}

	async function submitScore() {
		if (!loggedInJudge || !currentMatch) return;
		try {
			await api.submitScore(currentMatch.id, {
				judge_id: loggedInJudge.id,
				...myScore
			});

			scores = await api.getMatchScores(currentMatch.id);
		} catch (err) {
			console.error('Failed to submit score:', err);
		}
	}

	function getBot1Total() {
		return myScore.bot1_damage + myScore.bot1_aggression + myScore.bot1_control;
	}

	function getBot2Total() {
		return myScore.bot2_damage + myScore.bot2_aggression + myScore.bot2_control;
	}

	function getJudgeName(judgeId: string) {
		return judges.find((j) => j.id === judgeId)?.name || 'Unknown';
	}
</script>

<div class="p-6">
	<div class="header mb-6">
		<h1 class="header-title">Judging</h1>
		<div class="flex items-center gap-3">
			<select class="form-select" bind:value={selectedEventId} onchange={handleEventChange}>
				<option value="">Select Event</option>
				{#each events as event}
					<option value={event.id}>{event.name}</option>
				{/each}
			</select>
			{#if loggedInJudge}
				<div class="flex items-center gap-2 rounded-lg bg-green-500/10 px-3 py-2">
					<User size={16} class="text-green-400" />
					<span class="text-green-400">{loggedInJudge.name}</span>
					<button class="text-gray-400 hover:text-white" onclick={handleJudgeLogout}>×</button>
				</div>
			{/if}
		</div>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else if !loggedInJudge}
		<!-- Judge Login -->
		<div class="mx-auto max-w-md">
			<div class="card">
				<div class="card-header">
					<h2 class="font-semibold">Judge Login</h2>
				</div>
				<div class="card-body">
					{#if loginError}
						<div class="mb-4 rounded-lg bg-red-500/10 p-3 text-red-400">{loginError}</div>
					{/if}
					<div class="form-group">
						<label class="form-label" for="judgeCode">Judge Code</label>
						<input
							type="text"
							id="judgeCode"
							class="form-input"
							placeholder="Enter your judge code"
							bind:value={judgeCode}
							onkeydown={(e) => e.key === 'Enter' && handleJudgeLogin()}
						/>
					</div>
					<button class="btn btn-primary w-full" onclick={handleJudgeLogin}>
						<LogIn size={18} />
						Login
					</button>
				</div>
			</div>

			<!-- Judges Management -->
			<div class="card mt-6">
				<div class="card-header">
					<h2 class="font-semibold">Judges</h2>
					<button class="btn btn-sm btn-primary" onclick={() => (showAddJudgeModal = true)}>
						<Plus size={16} />
						Add Judge
					</button>
				</div>
				<div class="card-body p-0">
					{#if judges.length === 0}
						<div class="p-4 text-center text-gray-400">No judges registered</div>
					{:else}
						<div class="divide-y divide-gray-700">
							{#each judges as judge}
								<div class="flex items-center justify-between p-3">
									<div>
										<div class="font-medium">{judge.name}</div>
										<div class="text-sm text-gray-400">PIN: {judge.pin}</div>
									</div>
									<button class="btn btn-sm btn-danger" onclick={() => deleteJudge(judge)}>
										<Trash2 size={14} />
									</button>
								</div>
							{/each}
						</div>
					{/if}
				</div>
			</div>
		</div>
	{:else}
		<div class="grid gap-6 lg:grid-cols-3">
			<!-- Match Selection -->
			<div class="card lg:col-span-1">
				<div class="card-header">
					<h2 class="font-semibold">Active Matches</h2>
				</div>
				<div class="card-body max-h-96 overflow-y-auto p-0">
					{#if inProgressMatches.length === 0}
						<div class="p-4 text-center text-gray-400">No active matches</div>
					{:else}
						<div class="divide-y divide-gray-700">
							{#each inProgressMatches as match}
								<button
									class="w-full p-3 text-left transition-colors hover:bg-gray-800 {currentMatch?.id === match.id ? 'bg-blue-500/10' : ''}"
									onclick={() => selectMatch(match)}
								>
									<div class="text-sm text-gray-400">Match #{match.match_number}</div>
									<div class="font-medium">
										{match.bot1_name} vs {match.bot2_name}
									</div>
								</button>
							{/each}
						</div>
					{/if}
				</div>
			</div>

			<!-- Scoring Panel -->
			<div class="lg:col-span-2">
				{#if currentMatch}
					<div class="card mb-4">
						<div class="card-header">
							<div>
								<h2 class="text-lg font-semibold">Match #{currentMatch.match_number}</h2>
								<p class="text-gray-400">
									{currentMatch.bot1_name} vs {currentMatch.bot2_name}
								</p>
							</div>
							{#if scoredByMe}
								<span class="badge badge-success">
									<CheckCircle size={14} />
									Scored
								</span>
							{/if}
						</div>
					</div>

					<!-- Score Input -->
					<div class="grid-2 mb-4">
						<!-- Bot 1 -->
						<div class="card">
							<div class="card-header">
								<h3 class="font-semibold">{currentMatch.bot1_name}</h3>
								<span class="text-lg font-bold text-blue-400">{getBot1Total()}</span>
							</div>
							<div class="card-body">
								<div class="form-group">
									<label class="form-label" for="bot1-damage">Damage (0-5)</label>
									<input
										type="range"
										id="bot1-damage"
										min="0"
										max="5"
										class="w-full"
										bind:value={myScore.bot1_damage}
									/>
									<div class="text-center font-bold">{myScore.bot1_damage}</div>
								</div>
								<div class="form-group">
									<label class="form-label" for="bot1-aggression">Aggression (0-3)</label>
									<input
										type="range"
										id="bot1-aggression"
										min="0"
										max="3"
										class="w-full"
										bind:value={myScore.bot1_aggression}
									/>
									<div class="text-center font-bold">{myScore.bot1_aggression}</div>
								</div>
								<div class="form-group">
									<label class="form-label" for="bot1-control">Control (0-3)</label>
									<input
										type="range"
										id="bot1-control"
										min="0"
										max="3"
										class="w-full"
										bind:value={myScore.bot1_control}
									/>
									<div class="text-center font-bold">{myScore.bot1_control}</div>
								</div>
							</div>
						</div>

						<!-- Bot 2 -->
						<div class="card">
							<div class="card-header">
								<h3 class="font-semibold">{currentMatch.bot2_name}</h3>
								<span class="text-lg font-bold text-blue-400">{getBot2Total()}</span>
							</div>
							<div class="card-body">
								<div class="form-group">
									<label class="form-label" for="bot2-damage">Damage (0-5)</label>
									<input
										type="range"
										id="bot2-damage"
										min="0"
										max="5"
										class="w-full"
										bind:value={myScore.bot2_damage}
									/>
									<div class="text-center font-bold">{myScore.bot2_damage}</div>
								</div>
								<div class="form-group">
									<label class="form-label" for="bot2-aggression">Aggression (0-3)</label>
									<input
										type="range"
										id="bot2-aggression"
										min="0"
										max="3"
										class="w-full"
										bind:value={myScore.bot2_aggression}
									/>
									<div class="text-center font-bold">{myScore.bot2_aggression}</div>
								</div>
								<div class="form-group">
									<label class="form-label" for="bot2-control">Control (0-3)</label>
									<input
										type="range"
										id="bot2-control"
										min="0"
										max="3"
										class="w-full"
										bind:value={myScore.bot2_control}
									/>
									<div class="text-center font-bold">{myScore.bot2_control}</div>
								</div>
							</div>
						</div>
					</div>

					<button class="btn btn-primary w-full" onclick={submitScore}>
						<Gavel size={18} />
						{scoredByMe ? 'Update Score' : 'Submit Score'}
					</button>

					<!-- All Scores -->
					{#if scores.length > 0}
						<div class="card mt-4">
							<div class="card-header">
								<h3 class="font-semibold">All Scores</h3>
							</div>
							<div class="overflow-x-auto">
								<table class="table">
									<thead>
										<tr>
											<th>Judge</th>
											<th class="text-center">{currentMatch.bot1_name}</th>
											<th class="text-center">{currentMatch.bot2_name}</th>
										</tr>
									</thead>
									<tbody>
										{#each scores as score}
											<tr>
												<td>{getJudgeName(score.judge_id)}</td>
												<td class="text-center font-bold">
													{score.bot1_damage + score.bot1_aggression + score.bot1_control}
												</td>
												<td class="text-center font-bold">
													{score.bot2_damage + score.bot2_aggression + score.bot2_control}
												</td>
											</tr>
										{/each}
									</tbody>
								</table>
							</div>
						</div>
					{/if}
				{:else}
					<div class="card">
						<div class="empty-state">
							<Gavel size={48} class="mx-auto mb-4 opacity-50" />
							<h3 class="mb-2 text-lg font-medium">Select a Match</h3>
							<p class="text-gray-400">Choose an active match to score</p>
						</div>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>

<!-- Add Judge Modal -->
{#if showAddJudgeModal}
	<!-- svelte-ignore a11y_no_static_element_interactions a11y_interactive_supports_focus -->
	<div
		class="modal-overlay"
		role="dialog"
		aria-modal="true"
		tabindex="-1"
		onclick={() => (showAddJudgeModal = false)}
		onkeydown={(e) => e.key === 'Escape' && (showAddJudgeModal = false)}
	>
		<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_noninteractive_element_interactions -->
		<div class="modal" onclick={(e) => e.stopPropagation()}>
			<div class="modal-header">
				<h3 class="text-lg font-semibold">Add Judge</h3>
			</div>
			<div class="modal-body">
				<div class="form-group">
					<label class="form-label" for="judgeName">Judge Name</label>
					<input
						type="text"
						id="judgeName"
						class="form-input"
						placeholder="Enter judge name"
						bind:value={newJudgeName}
					/>
				</div>
			</div>
			<div class="modal-footer">
				<button class="btn btn-secondary" onclick={() => (showAddJudgeModal = false)}>Cancel</button>
				<button class="btn btn-primary" onclick={addJudge}>Add Judge</button>
			</div>
		</div>
	</div>
{/if}
