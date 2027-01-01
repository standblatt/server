<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import type { Event } from '#lib/api';
	import { formatLanes, withRange } from '#lib/format';
	import { slotTime, type OwnBooking } from './booking';

	let { bookings, event, club = false }: { bookings: OwnBooking[]; event: Event; club?: boolean } = $props();

	/** Lanes of a booking, with the range when the event has several. */
	const lanes = (b: OwnBooking) => withRange(event.ranges, b.rangeId, b.lanes.length === 1 ? $t`Lane ${b.lanes[0]}` : $t`lanes ${formatLanes(b.lanes)}`);
	/** Start and end of a booking in the event's time zone; the word joiner keeps them on one line. */
	const time = (b: OwnBooking) => `${slotTime(b.start, event.timezone)}–\u2060${slotTime(b.end, event.timezone)}`;
</script>

{#each bookings as b (`${b.rangeId}-${b.start}-${b.lanes}`)}
	<p class="flex items-start gap-1.5 text-sm text-amber-800 dark:text-amber-300" data-testid="booking-hint">
		<CalendarClock class="mt-0.5 size-4 shrink-0" />
		<span>{club ? $t`Reserved for ${b.club}: ${lanes(b)}, ${time(b)}` : $t`Reserved: ${lanes(b)}, ${time(b)}`}</span>
	</p>
{/each}
