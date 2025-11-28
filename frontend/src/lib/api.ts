// API utilities
const API_BASE = '/api';

async function fetchJSON<T>(url: string, options?: RequestInit): Promise<T> {
	const response = await fetch(`${API_BASE}${url}`, {
		headers: {
			'Content-Type': 'application/json',
			...options?.headers
		},
		...options
	});

	if (!response.ok) {
		const error = await response.text();
		throw new Error(error || response.statusText);
	}

	if (response.status === 204) {
		return {} as T;
	}

	return response.json();
}

export const api = {
	// Events
	getEvents: () => fetchJSON<Event[]>('/events'),
	getEvent: (id: string) => fetchJSON<Event>(`/events/${id}`),
	createEvent: (data: Partial<Event>) =>
		fetchJSON<Event>('/events', { method: 'POST', body: JSON.stringify(data) }),
	updateEvent: (id: string, data: Partial<Event>) =>
		fetchJSON<Event>(`/events/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	deleteEvent: (id: string) => fetchJSON(`/events/${id}`, { method: 'DELETE' }),

	// Weight Classes
	getWeightClasses: (eventId?: string) =>
		fetchJSON<WeightClass[]>(`/weight-classes${eventId ? `?event_id=${eventId}` : ''}`),
	createWeightClass: (data: Partial<WeightClass>) =>
		fetchJSON<WeightClass>('/weight-classes', { method: 'POST', body: JSON.stringify(data) }),
	updateWeightClass: (id: string, data: Partial<WeightClass>) =>
		fetchJSON<WeightClass>(`/weight-classes/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	deleteWeightClass: (id: string) => fetchJSON(`/weight-classes/${id}`, { method: 'DELETE' }),

	// Teams
	getTeams: (eventId?: string) => fetchJSON<Team[]>(`/teams${eventId ? `?event_id=${eventId}` : ''}`),
	createTeam: (data: Partial<Team>) =>
		fetchJSON<Team>('/teams', { method: 'POST', body: JSON.stringify(data) }),
	updateTeam: (id: string, data: Partial<Team>) =>
		fetchJSON<Team>(`/teams/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	deleteTeam: (id: string) => fetchJSON(`/teams/${id}`, { method: 'DELETE' }),

	// Bots
	getBots: (params?: { eventId?: string; weightClassId?: string; eligibleOnly?: boolean }) => {
		const query = new URLSearchParams();
		if (params?.eventId) query.set('event_id', params.eventId);
		if (params?.weightClassId) query.set('weight_class_id', params.weightClassId);
		if (params?.eligibleOnly) query.set('eligible_only', 'true');
		return fetchJSON<BotWithDetails[]>(`/bots?${query.toString()}`);
	},
	getBot: (id: string) => fetchJSON<BotWithDetails>(`/bots/${id}`),
	createBot: (data: Partial<Bot>) =>
		fetchJSON<Bot>('/bots', { method: 'POST', body: JSON.stringify(data) }),
	updateBot: (id: string, data: Partial<Bot>) =>
		fetchJSON<Bot>(`/bots/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	deleteBot: (id: string) => fetchJSON(`/bots/${id}`, { method: 'DELETE' }),

	// Check-ins
	getCheckIns: (eventId: string) => fetchJSON<CheckInWithBot[]>(`/check-ins?event_id=${eventId}`),
	getCheckIn: (botId: string) => fetchJSON<CheckIn>(`/check-ins/${botId}`),
	createCheckIn: (data: Partial<CheckIn>) =>
		fetchJSON<CheckIn>('/check-ins', { method: 'POST', body: JSON.stringify(data) }),
	updateCheckIn: (botId: string, data: Partial<CheckIn>) =>
		fetchJSON<CheckIn>(`/check-ins/${botId}`, { method: 'PUT', body: JSON.stringify(data) }),

	// Brackets
	getBrackets: (params?: { eventId?: string; weightClassId?: string }) => {
		const query = new URLSearchParams();
		if (params?.eventId) query.set('event_id', params.eventId);
		if (params?.weightClassId) query.set('weight_class_id', params.weightClassId);
		return fetchJSON<Bracket[]>(`/brackets?${query.toString()}`);
	},
	getBracket: (id: string) => fetchJSON<Bracket>(`/brackets/${id}`),
	createBracket: (data: Partial<Bracket>) =>
		fetchJSON<Bracket>('/brackets', { method: 'POST', body: JSON.stringify(data) }),
	updateBracket: (id: string, data: Partial<Bracket>) =>
		fetchJSON<Bracket>(`/brackets/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	deleteBracket: (id: string) => fetchJSON(`/brackets/${id}`, { method: 'DELETE' }),
	getBracketEntries: (bracketId: string) =>
		fetchJSON<BracketEntryWithBot[]>(`/brackets/${bracketId}/entries`),
	addBracketEntry: (bracketId: string, data: { bot_id: string; seed?: number }) =>
		fetchJSON(`/brackets/${bracketId}/entries`, { method: 'POST', body: JSON.stringify(data) }),
	removeBracketEntry: (bracketId: string, entryId: string) =>
		fetchJSON(`/brackets/${bracketId}/entries/${entryId}`, { method: 'DELETE' }),
	seedBracket: (bracketId: string, method: string, seeds?: string[]) =>
		fetchJSON(`/brackets/${bracketId}/seed`, {
			method: 'POST',
			body: JSON.stringify({ method, seeds })
		}),
	generateBracketMatches: (bracketId: string) =>
		fetchJSON(`/brackets/${bracketId}/generate`, { method: 'POST' }),
	lockBracket: (bracketId: string) => fetchJSON(`/brackets/${bracketId}/lock`, { method: 'POST' }),
	unlockBracket: (bracketId: string) =>
		fetchJSON(`/brackets/${bracketId}/unlock`, { method: 'POST' }),

	// Matches
	getMatches: (params?: { bracketId?: string; eventId?: string; status?: string }) => {
		const query = new URLSearchParams();
		if (params?.bracketId) query.set('bracket_id', params.bracketId);
		if (params?.eventId) query.set('event_id', params.eventId);
		if (params?.status) query.set('status', params.status);
		return fetchJSON<MatchWithDetails[]>(`/matches?${query.toString()}`);
	},
	getMatch: (id: string) => fetchJSON<MatchWithDetails>(`/matches/${id}`),
	updateMatch: (id: string, data: Partial<Match>) =>
		fetchJSON<Match>(`/matches/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	matchControl: (id: string, action: string, data?: { winner_id?: string; outcome?: string; fight_notes?: string; replay_mode?: boolean }) => {
		const body: Record<string, unknown> = { action };
		if (data?.winner_id) body.winner_id = data.winner_id;
		if (data?.outcome) body.outcome = data.outcome;
		if (data?.fight_notes) body.fight_notes = data.fight_notes;
		if (data?.replay_mode !== undefined) body.replay_mode = data.replay_mode;
		return fetchJSON(`/matches/${id}/control`, { method: 'POST', body: JSON.stringify(body) });
	},
	swapMatchBots: (id: string) => fetchJSON(`/matches/${id}/swap`, { method: 'POST' }),
	setActiveMatch: (id: string) => fetchJSON<LiveMatchState>(`/matches/${id}/set-active`, { method: 'POST' }),

	// Judges
	getJudges: (eventId?: string) =>
		fetchJSON<Judge[]>(`/judges${eventId ? `?event_id=${eventId}` : ''}`),
	createJudge: (data: Partial<Judge>) =>
		fetchJSON<Judge>('/judges', { method: 'POST', body: JSON.stringify(data) }),
	updateJudge: (id: string, data: Partial<Judge>) =>
		fetchJSON<Judge>(`/judges/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	deleteJudge: (id: string) => fetchJSON(`/judges/${id}`, { method: 'DELETE' }),
	judgeLogin: (eventId: string, name: string, pin: string) =>
		fetchJSON<Judge>('/judges/login', {
			method: 'POST',
			body: JSON.stringify({ event_id: eventId, name, pin })
		}),

	// Judge Scores
	getMatchScores: (matchId: string) => fetchJSON<JudgeScore[]>(`/matches/${matchId}/scores`),
	submitScore: (matchId: string, data: Partial<JudgeScore>) =>
		fetchJSON<JudgeScore>(`/matches/${matchId}/scores`, {
			method: 'POST',
			body: JSON.stringify(data)
		}),
	getScoreSummary: (matchId: string) =>
		fetchJSON<ScoreSummary>(`/matches/${matchId}/scores/summary`),
	clearMatchScores: (matchId: string) =>
		fetchJSON(`/matches/${matchId}/scores`, { method: 'DELETE' }),

	// Schedule
	getSchedule: (eventId: string) =>
		fetchJSON<ScheduleItemWithDetails[]>(`/schedule?event_id=${eventId}`),
	addToSchedule: (data: { event_id: string; match_id: string }) =>
		fetchJSON('/schedule', { method: 'POST', body: JSON.stringify(data) }),
	updateScheduleItem: (id: string, data: Partial<ScheduleItem>) =>
		fetchJSON(`/schedule/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	removeFromSchedule: (id: string) => fetchJSON(`/schedule/${id}`, { method: 'DELETE' }),
	setScheduleStatus: (id: string, status: string) =>
		fetchJSON(`/schedule/${id}/status`, { method: 'PUT', body: JSON.stringify({ status }) }),
	reorderSchedule: (items: { id: string; sort_order: number }[]) =>
		fetchJSON('/schedule/reorder', { method: 'POST', body: JSON.stringify({ items }) }),
	generateSchedule: (eventId: string) =>
		fetchJSON(`/schedule/generate?event_id=${eventId}`, { method: 'POST' }),
	getUpcomingMatches: (eventId: string, limit?: number) =>
		fetchJSON<UpcomingMatch[]>(`/schedule/upcoming?event_id=${eventId}&limit=${limit || 5}`),

	// Live State
	getLiveState: () => fetchJSON<LiveMatchState>('/live-state'),
	getLiveMatch: (matchId: string) => fetchJSON<LiveMatchState>(`/live-state/${matchId}`),

	// Import/Export
	importCSV: async (eventId: string, file: File) => {
		const formData = new FormData();
		formData.append('file', file);
		const response = await fetch(`${API_BASE}/events/${eventId}/import`, {
			method: 'POST',
			body: formData
		});
		return response.json();
	},
	exportEvent: async (eventId: string): Promise<Blob> => {
		const response = await fetch(`${API_BASE}/events/${eventId}/export`);
		if (!response.ok) {
			throw new Error('Export failed');
		}
		return response.blob();
	},

	// Sponsors
	getSponsors: (eventId: string) => fetchJSON<SponsorLogo[]>(`/sponsors?event_id=${eventId}`),
	createSponsor: (data: Partial<SponsorLogo>) =>
		fetchJSON<SponsorLogo>('/sponsors', { method: 'POST', body: JSON.stringify(data) }),
	updateSponsor: (id: string, data: Partial<SponsorLogo>) =>
		fetchJSON<SponsorLogo>(`/sponsors/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	deleteSponsor: (id: string) => fetchJSON(`/sponsors/${id}`, { method: 'DELETE' })
};

// Types
export interface Event {
	id: string;
	name: string;
	description: string;
	venue: string;
	start_date: string;
	end_date: string;
	logo_url: string;
	status: 'draft' | 'active' | 'completed';
	created_at: string;
	updated_at: string;
}

export interface WeightClass {
	id: string;
	event_id: string;
	name: string;
	min_weight: number;
	max_weight: number;
	unit: string;
	match_time: number;
	description: string;
	sort_order: number;
	created_at: string;
}

export interface Team {
	id: string;
	event_id: string;
	name: string;
	contact: string;
	email: string;
	phone: string;
	notes: string;
	created_at: string;
}

export interface Bot {
	id: string;
	event_id: string;
	team_id: string;
	weight_class_id: string;
	name: string;
	weapon_type: string;
	image_url: string;
	wins: number;
	losses: number;
	seed: number;
	notes: string;
	is_active: boolean;
	created_at: string;
	updated_at: string;
}

export interface BotWithDetails extends Bot {
	team_name: string;
	weight_class_name: string;
	check_in_status?: CheckIn;
}

export interface CheckIn {
	id: string;
	bot_id: string;
	weapon_lock: boolean;
	failsafe_test: boolean;
	link_test: boolean;
	weight_ok: boolean;
	actual_weight: number;
	compliance_notes: string;
	is_eligible: boolean;
	checked_in_by: string;
	checked_in_at: string | null;
	updated_at: string;
}

export interface CheckInWithBot {
	bot_id: string;
	bot_name: string;
	weapon_type: string;
	team_name: string;
	weight_class: string;
	check_in_id: string;
	weapon_lock: boolean;
	failsafe_test: boolean;
	link_test: boolean;
	weight_ok: boolean;
	actual_weight: number;
	compliance_notes: string;
	is_eligible: boolean;
	checked_in_by: string;
	checked_in_at: string | null;
}

export interface Bracket {
	id: string;
	event_id: string;
	weight_class_id: string;
	name: string;
	type: 'single_elimination' | 'double_elimination' | 'round_robin';
	status: 'draft' | 'active' | 'locked' | 'completed';
	seeding_method: 'manual' | 'random' | 'by_record';
	is_locked: boolean;
	created_at: string;
	updated_at: string;
}

export interface BracketEntry {
	id: string;
	bracket_id: string;
	bot_id: string;
	seed: number;
	position: number;
	is_eliminated: boolean;
	loss_bracket: boolean;
	created_at: string;
}

export interface BracketEntryWithBot extends BracketEntry {
	bot_name: string;
	team_name: string;
}

export interface Match {
	id: string;
	bracket_id: string;
	weight_class_id: string;
	event_id: string;
	round: number;
	match_number: number;
	bot1_id: string | null;
	bot2_id: string | null;
	winner_id: string | null;
	loser_id: string | null;
	outcome: string;
	bot1_score: number;
	bot2_score: number;
	status: 'pending' | 'queued' | 'on_deck' | 'in_progress' | 'completed' | 'cancelled';
	timer_seconds: number;
	timer_remaining: number;
	is_loss_bracket: boolean;
	next_match_id: string | null;
	next_match_slot: number;
	loss_next_match_id: string | null;
	fight_notes: string;
	scheduled_time: string | null;
	started_at: string | null;
	completed_at: string | null;
	created_at: string;
	updated_at: string;
}

export interface MatchWithDetails extends Match {
	bot1_name: string;
	bot2_name: string;
	winner_name: string;
	weight_class_name: string;
	bracket_name: string;
}

export interface Judge {
	id: string;
	event_id: string;
	name: string;
	pin: string;
	is_active: boolean;
	created_at: string;
}

export interface JudgeScore {
	id: string;
	match_id: string;
	judge_id: string;
	judge_name: string;
	bot1_aggression: number;
	bot1_control: number;
	bot1_damage: number;
	bot2_aggression: number;
	bot2_control: number;
	bot2_damage: number;
	bot1_total: number;
	bot2_total: number;
	submitted_at: string;
}

export interface ScoreSummary {
	scores: JudgeScore[];
	bot1_total: number;
	bot2_total: number;
	suggested_winner: 'bot1' | 'bot2' | 'tie';
	bot1_name: string;
	bot2_name: string;
}

export interface ScheduleItem {
	id: string;
	event_id: string;
	match_id: string;
	sort_order: number;
	status: 'queued' | 'on_deck' | 'in_progress' | 'completed' | 'skipped';
	estimated_time: string | null;
	notes: string;
	created_at: string;
	updated_at: string;
}

export interface ScheduleItemWithDetails extends ScheduleItem {
	match: MatchWithDetails;
}

export interface UpcomingMatch {
	schedule_id: string;
	sort_order: number;
	status: string;
	match_id: string;
	round: number;
	match_number: number;
	bot1_name: string;
	bot2_name: string;
	bot1_wins: number;
	bot1_losses: number;
	bot2_wins: number;
	bot2_losses: number;
	weight_class_name: string;
}

export interface LiveMatchState {
	match_id: string;
	event_name: string;
	event_logo: string;
	weight_class_name: string;
	bot1_name: string;
	bot2_name: string;
	bot1_wins: number;
	bot1_losses: number;
	bot2_wins: number;
	bot2_losses: number;
	timer_seconds: number;
	timer_remaining: number;
	timer_running: boolean;
	status: string;
	winner_name: string;
	outcome: string;
	fight_notes: string;
	replay_mode: boolean;
}

export interface SponsorLogo {
	id: string;
	event_id: string;
	name: string;
	image_url: string;
	sort_order: number;
	is_active: boolean;
	created_at: string;
}

// WebSocket
export type WSMessageType =
	| 'match_update'
	| 'timer_update'
	| 'bracket_update'
	| 'schedule_update'
	| 'score_update'
	| 'checkin_update'
	| 'event_update'
	| 'live_state';

export interface WSMessage {
	type: WSMessageType;
	payload: unknown;
	data?: unknown; // alias for payload for compatibility
}

export function createWebSocket(onMessage: (msg: WSMessage) => void, room?: string): WebSocket {
	const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
	const wsUrl = `${protocol}//${window.location.host}/ws${room ? `?room=${room}` : ''}`;

	const ws = new WebSocket(wsUrl);

	ws.onmessage = (event) => {
		try {
			const msg = JSON.parse(event.data) as WSMessage;
			onMessage(msg);
		} catch (e) {
			console.error('WebSocket message parse error:', e);
		}
	};

	ws.onerror = (error) => {
		console.error('WebSocket error:', error);
	};

	return ws;
}

// Utilities
export function formatTime(seconds: number): string {
	const mins = Math.floor(seconds / 60);
	const secs = seconds % 60;
	return `${mins}:${secs.toString().padStart(2, '0')}`;
}

export function formatDate(dateStr: string): string {
	if (!dateStr) return '';
	const date = new Date(dateStr);
	return date.toLocaleDateString('en-US', {
		year: 'numeric',
		month: 'short',
		day: 'numeric'
	});
}

export function formatDateTime(dateStr: string): string {
	if (!dateStr) return '';
	const date = new Date(dateStr);
	return date.toLocaleString('en-US', {
		year: 'numeric',
		month: 'short',
		day: 'numeric',
		hour: 'numeric',
		minute: '2-digit'
	});
}

export function getStatusBadgeClass(status: string): string {
	switch (status) {
		case 'completed':
			return 'badge-success';
		case 'in_progress':
			return 'badge-warning';
		case 'on_deck':
			return 'badge-info';
		case 'pending':
		case 'queued':
			return 'badge-gray';
		case 'cancelled':
		case 'skipped':
			return 'badge-danger';
		default:
			return 'badge-gray';
	}
}

export function getOutcomeLabel(outcome: string): string {
	switch (outcome) {
		case 'ko':
			return 'KO';
		case 'tapout':
			return 'Tapout';
		case 'split_decision':
			return 'Split Decision';
		case 'unanimous_decision':
			return 'Unanimous Decision';
		case 'forfeit':
			return 'Forfeit';
		default:
			return outcome;
	}
}

export function getBracketTypeLabel(type: string): string {
	switch (type) {
		case 'single_elimination':
			return 'Single Elimination';
		case 'double_elimination':
			return 'Double Elimination';
		case 'round_robin':
			return 'Round Robin';
		default:
			return type;
	}
}
