<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type Event } from '$lib/api';
	import { Calendar, Plus, Edit, Trash2, MapPin, Clock } from 'lucide-svelte';

	let events = $state<Event[]>([]);
	let loading = $state(true);
	let showDeleteModal = $state(false);
	let eventToDelete = $state<Event | null>(null);

	onMount(async () => {
		await loadEvents();
	});

	async function loadEvents() {
		try {
			events = await api.getEvents();
		} catch (err) {
			console.error('Failed to load events:', err);
		} finally {
			loading = false;
		}
	}

	async function deleteEvent() {
		if (!eventToDelete) return;
		try {
			await api.deleteEvent(eventToDelete.id);
			events = events.filter((e) => e.id !== eventToDelete?.id);
			showDeleteModal = false;
			eventToDelete = null;
		} catch (err) {
			console.error('Failed to delete event:', err);
		}
	}

	function confirmDelete(event: Event) {
		eventToDelete = event;
		showDeleteModal = true;
	}
</script>

<div class="p-6">
	<div class="header mb-6">
		<h1 class="header-title">Events</h1>
		<a href="/events/new" class="btn btn-primary">
			<Plus size={18} />
			New Event
		</a>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-12">
			<div class="spinner"></div>
		</div>
	{:else if events.length === 0}
		<div class="card">
			<div class="empty-state">
				<Calendar size={48} class="mx-auto mb-4 opacity-50" />
				<h3 class="mb-2 text-lg font-medium">No Events Yet</h3>
				<p class="mb-4 text-gray-400">Create your first robot combat event</p>
				<a href="/events/new" class="btn btn-primary">
					<Plus size={18} />
					Create Event
				</a>
			</div>
		</div>
	{:else}
		<div class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
			{#each events as event}
				<div class="card">
					<div class="card-body">
						<div class="mb-3 flex items-start justify-between">
							<span
								class="badge"
								class:badge-success={event.status === 'active'}
								class:badge-gray={event.status === 'draft'}
								class:badge-info={event.status === 'completed'}
							>
								{event.status}
							</span>
							<div class="flex gap-1">
								<a href="/events/{event.id}/edit" class="btn btn-sm btn-secondary p-1.5">
									<Edit size={14} />
								</a>
								<button class="btn btn-sm btn-danger p-1.5" onclick={() => confirmDelete(event)}>
									<Trash2 size={14} />
								</button>
							</div>
						</div>
						<a href="/events/{event.id}" class="group">
							<h3 class="mb-2 text-lg font-semibold transition-colors group-hover:text-blue-400">
								{event.name}
							</h3>
						</a>
						{#if event.venue}
							<div class="mb-1 flex items-center gap-2 text-sm text-gray-400">
								<MapPin size={14} />
								{event.venue}
							</div>
						{/if}
						{#if event.start_date}
							<div class="mb-3 flex items-center gap-2 text-sm text-gray-400">
								<Clock size={14} />
								{new Date(event.start_date).toLocaleDateString()}
								{#if event.end_date}
									- {new Date(event.end_date).toLocaleDateString()}
								{/if}
							</div>
						{/if}
						<div class="mt-3 border-t border-gray-700 pt-3">
							<a href="/events/{event.id}" class="btn btn-secondary w-full"> Manage Event </a>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<!-- Delete Modal -->
{#if showDeleteModal && eventToDelete}
	<!-- svelte-ignore a11y_no_static_element_interactions a11y_interactive_supports_focus -->
	<div
		class="modal-overlay"
		role="dialog"
		aria-modal="true"
		tabindex="-1"
		onclick={() => (showDeleteModal = false)}
		onkeydown={(e) => e.key === 'Escape' && (showDeleteModal = false)}
	>
		<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_noninteractive_element_interactions -->
		<div class="modal" onclick={(e) => e.stopPropagation()}>
			<div class="modal-header">
				<h3 class="text-lg font-semibold">Delete Event</h3>
			</div>
			<div class="modal-body">
				<p>
					Are you sure you want to delete <strong>{eventToDelete.name}</strong>? This will also
					delete all associated bots, brackets, and matches.
				</p>
			</div>
			<div class="modal-footer">
				<button class="btn btn-secondary" onclick={() => (showDeleteModal = false)}>Cancel</button>
				<button class="btn btn-danger" onclick={deleteEvent}>Delete Event</button>
			</div>
		</div>
	</div>
{/if}
