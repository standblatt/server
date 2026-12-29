<script lang="ts">
	import { t } from 'lingui-for-svelte/macro';
	import { Badge } from './components/ui/badge';
</script>

<Badge variant="outline" class="ml-1 align-middle font-normal" title={$t`Shot elsewhere`}>{$t`remote`}</Badge>
