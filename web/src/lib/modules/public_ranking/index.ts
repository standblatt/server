import { msg } from '@lingui/core/macro';
import QrCode from '@lucide/svelte/icons/qr-code';
import type { ModuleUI } from '../types';

export default {
	label: msg`Ranking by QR code`,
	description: msg`A QR code on the result sheet leads the shooter to a public page with their rank and the ranking, also after the event.`,
	help: 'how-to/public-ranking',
	icon: QrCode,
	configPage: () => import('./ConfigPage.svelte'),
	programmeSections: [{ after: 'basics', load: () => import('./ProgrammeSection.svelte') }]
} satisfies ModuleUI;
