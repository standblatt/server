import { createQuery, keepPreviousData, type QueryClient } from '@tanstack/svelte-query';
import { api, call, type Event, type EventInput } from './api';

export const keys = {
	ranges: (t: number) => ['tenants', t, 'ranges'],
	events: (t: number) => ['tenants', t, 'events'],
	event: (t: number, e: number) => ['tenants', t, 'events', e],
	users: (t: number) => ['tenants', t, 'users'],
	roles: (t: number) => ['tenants', t, 'roles'],
	clubs: (t: number) => ['tenants', t, 'clubs'],
	layouts: (t: number) => ['tenants', t, 'layouts'],
	shooters: (t: number) => ['tenants', t, 'shooters'],
	shooter: (t: number, s: number) => ['tenants', t, 'shooters', s],
	programmes: (t: number, e: number) => ['tenants', t, 'events', e, 'programmes'],
	programme: (t: number, e: number, p: number) => ['tenants', t, 'events', e, 'programmes', p],
	registrations: (t: number, e: number) => ['tenants', t, 'events', e, 'registrations'],
	completed: (t: number, e: number) => [...keys.registrations(t, e), 'completed'] as const,
	lanes: (t: number, e: number) => ['tenants', t, 'events', e, 'lanes'],
	stats: (t: number, e: number) => ['tenants', t, 'events', e, 'stats'],
	rankings: (t: number, e: number) => ['tenants', t, 'events', e, 'rankings'],
	classificationRankings: (t: number, e: number) => ['tenants', t, 'events', e, 'rankings', 'classifications'],
	classifications: (t: number, e: number) => ['tenants', t, 'events', e, 'programmes', 'classifications'],
	kioskTokens: (t: number, e: number) => ['tenants', t, 'events', e, 'kiosk-tokens'],
	helperCodes: (t: number, e: number) => ['tenants', t, 'events', e, 'helper-codes'],
	reports: (t: number, e: number) => ['tenants', t, 'events', e, 'reports'],
	booking: (t: number, e: number) => ['tenants', t, 'events', e, 'booking'],
	reservations: (t: number, e: number) => ['tenants', t, 'events', e, 'reservations']
};

/** Path parameters for tenant-scoped API calls. */
const path = (tenantId: number) => ({ params: { path: { tenantId } } });

/** Query of the tenant's ranges. */
export function rangesQuery(tenantId: () => number) {
	return createQuery(() => ({
		queryKey: keys.ranges(tenantId()),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/ranges', path(tenantId())))
	}));
}

/** Query of the club's print forms; enabled is false while the forms module is off. */
export function layoutsQuery(tenantId: () => number, enabled: () => boolean = () => true) {
	return createQuery(() => ({
		queryKey: keys.layouts(tenantId()),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/layouts', path(tenantId()))),
		enabled: enabled()
	}));
}

/** Query of the club's roles with their permissions and member counts. */
export function rolesQuery(tenantId: () => number) {
	return createQuery(() => ({
		queryKey: keys.roles(tenantId()),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/roles', path(tenantId())))
	}));
}

/** Query of the tenant's events. */
export function eventsQuery(tenantId: () => number, enabled: () => boolean = () => true) {
	return createQuery(() => ({
		enabled: enabled(),
		queryKey: keys.events(tenantId()),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/events', path(tenantId())))
	}));
}

/** Query of the tenant's users. */
export function usersQuery(tenantId: () => number) {
	return createQuery(() => ({
		queryKey: keys.users(tenantId()),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/users', path(tenantId())))
	}));
}

/** Query of the tenant's clubs. */
export function clubsQuery(tenantId: () => number) {
	return createQuery(() => ({
		queryKey: keys.clubs(tenantId()),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/clubs', path(tenantId())))
	}));
}

/** Query of one event; waits while the IDs are still 0. */
export function eventQuery(tenantId: () => number, eventId: () => number) {
	return createQuery(() => ({
		queryKey: keys.event(tenantId(), eventId()),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/events/{eventId}', { params: { path: { tenantId: tenantId(), eventId: eventId() } } })),
		enabled: tenantId() > 0 && eventId() > 0
	}));
}

/** Query of the programmes of an event. */
export function programmesQuery(tenantId: () => number, eventId: () => number) {
	return createQuery(() => ({
		queryKey: keys.programmes(tenantId(), eventId()),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/events/{eventId}/programmes', { params: { path: { tenantId: tenantId(), eventId: eventId() } } }))
	}));
}

/** Query of the lane states of an event, per range. */
export function lanesQuery(tenantId: () => number, eventId: () => number) {
	return createQuery(() => ({
		queryKey: keys.lanes(tenantId(), eventId()),
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/events/{eventId}/lanes', { params: { path: { tenantId: tenantId(), eventId: eventId() } } }))
	}));
}

/** Query of the waiting and shooting registrations of an event. */
export function registrationsQuery(tenantId: () => number, eventId: () => number) {
	return createQuery(() => ({
		queryKey: keys.registrations(tenantId(), eventId()),
		queryFn: () =>
			call(api.GET('/api/tenants/{tenantId}/events/{eventId}/registrations', { params: { path: { tenantId: tenantId(), eventId: eventId() } } }))
	}));
}

/** Query of a page of the completed registrations of an event, the latest first; with shooters, only theirs. */
export function completedQuery(tenantId: () => number, eventId: () => number, options: () => { page?: number; size: number; shooters?: number[]; enabled: boolean }) {
	return createQuery(() => {
		const { page = 0, size, shooters = [], enabled } = options();
		return {
			queryKey: [...keys.completed(tenantId(), eventId()), page, size, shooters],
			queryFn: async () => {
				const res = api.GET('/api/tenants/{tenantId}/events/{eventId}/registrations', {
					params: { path: { tenantId: tenantId(), eventId: eventId() }, query: { completed: true, shooters, limit: size, offset: page * size } }
				});
				const items = await call(res);
				return { items, total: Number((await res).response.headers.get('X-Total-Count') ?? items.length) };
			},
			placeholderData: keepPreviousData,
			enabled
		};
	});
}

/** Query of the booking requests of an event. */
export function bookingRequestsQuery(tenantId: () => number, eventId: () => number, enabled: () => boolean = () => true) {
	return createQuery(() => ({
		queryKey: [...keys.booking(tenantId(), eventId()), 'requests'],
		queryFn: () => call(api.GET('/api/tenants/{tenantId}/events/{eventId}/booking-requests', { params: { path: { tenantId: tenantId(), eventId: eventId() } } })),
		enabled: enabled()
	}));
}

/** The editable fields of an event, for an update that changes only some of them. */
const eventInput = (ev: Event): EventInput => ({
	name: ev.name,
	startsOn: ev.startsOn,
	rangeIds: ev.ranges.map((r) => r.id),
	schedule: ev.schedule,
	organizer: ev.organizer,
	timezone: ev.timezone,
	locale: ev.locale,
	settings: ev.settings
});

/** Saves an event with some fields changed and refreshes everything of it. */
export async function updateEvent(queryClient: QueryClient, tenantId: number, ev: Event, patch: Partial<EventInput>) {
	await call(api.PUT('/api/tenants/{tenantId}/events/{eventId}', { params: { path: { tenantId, eventId: ev.id } }, body: { ...eventInput(ev), ...patch } }));
	await queryClient.invalidateQueries({ queryKey: keys.events(tenantId) });
	await queryClient.invalidateQueries({ queryKey: keys.event(tenantId, ev.id) });
}
