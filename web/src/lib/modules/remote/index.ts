import { msg } from '@lingui/core/macro';
import Globe from '@lucide/svelte/icons/globe';
import type { ModuleUI } from '../types';

export default {
	label: msg`Remote shooters`,
	description: msg`Shooters of other clubs shoot at home and send their results in: registered without a lane, their results marked as remote in the rankings.`,
	help: 'how-to/remote-shooters',
	icon: Globe
} satisfies ModuleUI;
