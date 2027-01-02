// @ts-nocheck: the fixtures hold only the fields capture.ts reads.
// Runs with `npm test`, in Node alone: capture.ts is plain logic. Its two helpers come from a file with Svelte runes,
// which Node cannot load, so they are replaced here.
import assert from 'node:assert/strict';
import { registerHooks } from 'node:module';
import { test } from 'node:test';

const helpers = `data:text/javascript,
	export const uuid = () => 'new-id';
	export const localInput = (d) => new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16);`;
registerHooks({
	resolve: (name, context, next) => (name === '#lib/my.svelte' ? { url: helpers.replace(/\s+/g, ' '), shortCircuit: true } : next(name, context))
});
const { complete, filled, fromSession, newDraft, seriesTotal, toInput, totals, typeKey, typeShot } = await import('./capture.ts');

const discipline = { id: 7, seriesCount: 3, shotsPerSeries: 5 };

/** Types keys one after the other and returns the committed values and what is left in the field. */
function type(step, keys) {
	let buf = '';
	const values = [];
	for (const key of keys) {
		const r = step(buf, key);
		buf = r.buf;
		if (r.commit !== undefined) values.push(r.commit);
	}
	return { values, buf };
}

test('number pad: a value is committed once no other digit fits', () => {
	const whole = (buf, key) => typeKey(buf, key, 100, false);
	assert.deepEqual(type(whole, '9588'), { values: [95, 88], buf: '' });
	assert.deepEqual(type(whole, '100'), { values: [100], buf: '' });
	assert.deepEqual(type(whole, '9'), { values: [], buf: '9' });
	assert.deepEqual(type(whole, ['9', 'back', '8', '7']), { values: [87], buf: '' });
	assert.deepEqual(type(whole, '9.5'), { values: [95], buf: '' }, 'no point in whole numbers');
	const small = (buf, key) => typeKey(buf, key, 54, false);
	assert.deepEqual(type(small, '7'), { values: [7], buf: '' }, '7 cannot become a valid number of two digits');
	assert.deepEqual(type(small, '574'), { values: [54], buf: '' }, '57 is above the maximum, the 7 is ignored');
});

test('number pad: decimals get their point by themselves', () => {
	const decimal = (buf, key) => typeKey(buf, key, 109, true);
	assert.deepEqual(type(decimal, '987'), { values: [98.7], buf: '' });
	assert.deepEqual(type(decimal, '1043'), { values: [104.3], buf: '' });
	assert.deepEqual(type(decimal, '9.5'), { values: [9.5], buf: '' });
	assert.deepEqual(type(decimal, '.5'), { values: [0.5], buf: '' });
	assert.deepEqual(type(decimal, '1095'), { values: [], buf: '109.' }, 'above the maximum');
});

test('single shots: two digits, three after a ten', () => {
	assert.deepEqual(type(typeShot, '97104109'), { values: [9.7, 10.4, 10.9], buf: '' });
	assert.deepEqual(type(typeShot, '10'), { values: [], buf: '10' });
	assert.deepEqual(type(typeShot, ['9', 'back', '8', '1']), { values: [8.1], buf: '' });
	assert.deepEqual(type(typeShot, '00'), { values: [0], buf: '' });
});

test('totals count only filled series and do not drift', () => {
	const d = newDraft(discipline);
	assert.deepEqual(totals(d), { points: 0, shots: 0 });
	d.series[0].total = 0;
	d.series[1].values = [{ v: 10.1 }, { v: 10.2 }, { v: 0.1 }];
	assert.equal(seriesTotal(d.series[1]), 20.4);
	assert.deepEqual(totals(d), { points: 20.4, shots: 8 });
	assert.deepEqual(d.series.map(filled), [true, true, false]);
	assert.deepEqual(d.series.map(complete), [true, false, false]);
	d.series[1].values = [{ v: 0.1 }, { v: 0.2 }];
	assert.equal(seriesTotal(d.series[1]), 0.3);
	d.series[1].values = [];
	assert.equal(filled(d.series[1]), false);
});

test('the upload has only filled series, and positions only when every shot has one', () => {
	const d = newDraft(discipline, 4);
	d.startedAt = '2027-01-02T14:30';
	d.series[0].values = [{ v: 9.5, x: 0, y: 0 }, { v: 10.2, x: -1.5, y: 2 }];
	d.series[1].values = [{ v: 9, x: 1, y: 1 }, { v: 8 }];
	const input = toInput(d);
	assert.deepEqual(input.series, [
		{ shots: 2, total: 19.7, values: [9.5, 10.2], x: [0, -1.5], y: [0, 2] },
		{ shots: 2, total: 17, values: [9, 8] }
	]);
	assert.equal(input.startedAt, new Date(2027, 0, 2, 14, 30).toISOString());
	assert.deepEqual([input.clientId, input.weaponId, 'rating' in input], ['new-id', 4, false]);
});

test('editing keeps everything of a saved session and sends no new ID', () => {
	const saved = {
		id: 12, disciplineId: 7, kind: 'competition', startedAt: '2027-01-02T13:30:00.000Z', title: 'Cup', place: 'Range', notes: 'wind', tags: ['a'], weaponId: 3, rating: 4,
		series: [{ shots: 2, total: 19.7, values: [9.5, 10.2], x: [0, -1.5], y: [0, 2] }, { shots: 5, total: 48 }]
	};
	const d = fromSession(saved);
	assert.equal(d.mode, 'target');
	const { id, ...rest } = saved;
	assert.equal(id, d.editId);
	assert.deepEqual(toInput(d), { ...rest, clientId: undefined });
	assert.equal(fromSession({ ...saved, series: [{ shots: 1, total: 9, values: [9] }] }).mode, 'shots');
	assert.equal(fromSession({ ...saved, series: [{ shots: 5, total: 48 }] }).mode, 'totals');
});
