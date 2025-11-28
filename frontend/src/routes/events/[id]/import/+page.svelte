<script lang="ts">
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, type Event as EventType } from '$lib/api';
	import { ArrowLeft, Upload, FileText, AlertCircle, CheckCircle } from 'lucide-svelte';

	let event = $state<EventType | null>(null);
	let loading = $state(true);
	let uploading = $state(false);
	let file = $state<File | null>(null);
	let result = $state<{ success: boolean; message: string } | null>(null);

	const eventId = $derived($page.params.id);

	onMount(async () => {
		if (!eventId) return;
		try {
			event = await api.getEvent(eventId);
		} catch (err) {
			console.error('Failed to load event:', err);
		} finally {
			loading = false;
		}
	});

	function handleFileSelect(e: Event) {
		const input = e.target as HTMLInputElement;
		if (input.files && input.files.length > 0) {
			file = input.files[0];
			result = null;
		}
	}

	async function handleUpload() {
		if (!file) return;

		uploading = true;
		result = null;

		try {
			const formData = new FormData();
			formData.append('file', file);

			const response = await fetch(`http://localhost:8080/api/events/${eventId}/import`, {
				method: 'POST',
				body: formData
			});

			if (response.ok) {
				const data = await response.json();
				result = {
					success: true,
					message: `Successfully imported ${data.teams_imported || 0} teams and ${data.bots_imported || 0} bots`
				};
			} else {
				const error = await response.text();
				result = { success: false, message: error || 'Import failed' };
			}
		} catch (err) {
			result = { success: false, message: 'Failed to upload file' };
		} finally {
			uploading = false;
		}
	}
</script>

<div class="p-6">
	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else if !event}
		<div class="card">
			<div class="empty-state">
				<h3 class="mb-2 text-lg font-medium">Event Not Found</h3>
				<a href="/events" class="btn btn-primary">Back to Events</a>
			</div>
		</div>
	{:else}
		<div class="header mb-6">
			<div class="flex items-center gap-4">
				<a href="/events/{eventId}" class="btn btn-secondary p-2">
					<ArrowLeft size={18} />
				</a>
				<h1 class="header-title">Import Data</h1>
			</div>
		</div>

		<div class="grid gap-6 lg:grid-cols-2">
			<!-- Import Section -->
			<div class="card">
				<div class="card-header">
					<h2 class="font-semibold">Import Teams & Bots</h2>
				</div>
				<div class="card-body">
					<p class="mb-4 text-gray-400">
						Upload a CSV file containing team and bot information. The file should have the
						following columns:
					</p>

					<div class="mb-6 rounded-lg bg-gray-800 p-4">
						<code class="text-sm text-green-400">
							team_name, bot_name, weight_class, weight, wins, losses
						</code>
					</div>

					<div class="form-group">
						<label class="form-label" for="csvFile">CSV File</label>
						<div class="relative">
							<input
								type="file"
								id="csvFile"
								accept=".csv"
								class="form-input"
								onchange={handleFileSelect}
							/>
						</div>
					</div>

					{#if file}
						<div class="mb-4 flex items-center gap-2 text-gray-400">
							<FileText size={18} />
							{file.name} ({(file.size / 1024).toFixed(1)} KB)
						</div>
					{/if}

					{#if result}
						<div
							class="mb-4 flex items-center gap-2 rounded-lg p-3 {result.success ? 'bg-green-500/10 text-green-400' : 'bg-red-500/10 text-red-400'}"
						>
							{#if result.success}
								<CheckCircle size={18} />
							{:else}
								<AlertCircle size={18} />
							{/if}
							{result.message}
						</div>
					{/if}

					<button
						class="btn btn-primary w-full"
						disabled={!file || uploading}
						onclick={handleUpload}
					>
						<Upload size={18} />
						{uploading ? 'Importing...' : 'Import Data'}
					</button>
				</div>
			</div>

			<!-- CSV Format Help -->
			<div class="card">
				<div class="card-header">
					<h2 class="font-semibold">CSV Format Example</h2>
				</div>
				<div class="card-body">
					<div class="overflow-x-auto">
						<table class="table text-sm">
							<thead>
								<tr>
									<th>team_name</th>
									<th>bot_name</th>
									<th>weight_class</th>
									<th>weight</th>
									<th>wins</th>
									<th>losses</th>
								</tr>
							</thead>
							<tbody>
								<tr>
									<td>Team Alpha</td>
									<td>Destructor</td>
									<td>Antweight</td>
									<td>450</td>
									<td>5</td>
									<td>2</td>
								</tr>
								<tr>
									<td>Team Alpha</td>
									<td>Mini Mayhem</td>
									<td>Fairyweight</td>
									<td>140</td>
									<td>3</td>
									<td>1</td>
								</tr>
								<tr>
									<td>Bot Builders</td>
									<td>Crusher</td>
									<td>Antweight</td>
									<td>448</td>
									<td>8</td>
									<td>4</td>
								</tr>
							</tbody>
						</table>
					</div>

					<div class="mt-4 text-sm text-gray-400">
						<p class="mb-2"><strong>Notes:</strong></p>
						<ul class="list-inside list-disc space-y-1">
							<li>Weight should be in grams</li>
							<li>Weight class should match existing weight classes</li>
							<li>Teams with the same name will be grouped together</li>
							<li>Duplicate bots (same name + team) will be updated</li>
						</ul>
					</div>
				</div>
			</div>
		</div>
	{/if}
</div>
