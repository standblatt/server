import { msg } from '@lingui/core/macro';
import Dices from '@lucide/svelte/icons/dices';
import type { ModuleUI } from '../types';

export default {
	label: msg`Multiplier`,
	description: msg`Every shooter gets a factor per programme, e.g. a card drawn before shooting; the total is the points times the factor.`,
	help: 'user-guide/programmes#multiplier',
	icon: Dices,
	programmeSections: [{ after: 'series', load: () => import('./ProgrammeSection.svelte') }]
} satisfies ModuleUI;
