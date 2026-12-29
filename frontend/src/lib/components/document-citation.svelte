<script lang="ts">
	// Citação do documento em APA e ABNT (ver CONTEXT.md). O servidor monta os
	// textos (POST /api/pdfs/{id}/citation) sem gravar; este card salva pelo
	// PATCH do próprio `pdf.id`, porque gerar leva segundos e a página pode já
	// mostrar outro documento quando a resposta chega.
	import { tick } from 'svelte';
	import { apiJSON } from '#lib/api.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import type { PDF } from '#lib/types.ts';

	type Field = 'citation_apa' | 'citation_abnt';
	type Generated = Record<Field, string> & {
		missing: string[];
		source: 'crossref' | 'document';
		notice: string;
	};

	let { pdf, onSaved }: { pdf: PDF; onSaved: (updated: PDF) => void } = $props();

	const styles: { field: Field; label: string }[] = [
		{ field: 'citation_apa', label: 'APA' },
		{ field: 'citation_abnt', label: 'ABNT' }
	];

	let busy = $state(false);
	let error = $state('');
	let result = $state<Generated | null>(null);
	let editing = $state<Field | null>(null);
	let draft = $state('');
	let saving = false; // clicar em Concluir também dispara o blur do campo
	let draftEl = $state<HTMLTextAreaElement>();
	let copied = $state<Field | null>(null);

	async function save(body: Partial<Record<Field, string>>) {
		onSaved(await apiJSON<PDF>(`/pdfs/${pdf.id}`, { method: 'PATCH', body }));
	}

	async function generate() {
		if ((pdf.citation_apa || pdf.citation_abnt) && !confirm('Substituir as citações atuais pelas geradas pela IA?')) return;
		busy = true;
		error = '';
		result = null;
		try {
			const generated = await apiJSON<Generated>(`/pdfs/${pdf.id}/citation`, { method: 'POST' });
			await save({ citation_apa: generated.citation_apa, citation_abnt: generated.citation_abnt });
			result = generated;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Falha ao gerar a citação';
		} finally {
			busy = false;
		}
	}

	async function edit(field: Field) {
		draft = pdf[field];
		editing = field;
		await tick();
		draftEl?.focus();
	}

	async function finishEditing() {
		const field = editing;
		if (!field || saving) return;
		saving = true;
		error = '';
		try {
			if (draft.trim() !== pdf[field]) await save({ [field]: draft.trim() });
			editing = null;
		} catch (err) {
			// O campo continua aberto: o texto digitado não se perde.
			error = err instanceof Error ? err.message : 'Falha ao salvar a citação';
		} finally {
			saving = false;
		}
	}

	/** Copia nos dois formatos: editores ricos colam com itálico e negrito, os
	 * simples colam o texto sem as marcas. */
	async function copy(field: Field) {
		const html = pdf[`${field}_html`];
		const text = new DOMParser().parseFromString(html, 'text/html').body.textContent ?? '';
		error = '';
		try {
			await navigator.clipboard.write([
				new ClipboardItem({
					'text/html': new Blob([html], { type: 'text/html' }),
					'text/plain': new Blob([text], { type: 'text/plain' })
				})
			]);
			copied = field;
			setTimeout(() => (copied = null), 2000);
		} catch {
			error = 'Não foi possível copiar a citação';
		}
	}
</script>

<div class="space-y-3 rounded-lg border border-border p-4">
	<div class="flex items-center justify-between gap-2">
		<h2 class="text-sm font-medium">Citação</h2>
		<Button variant="outline" size="sm" onclick={generate} disabled={busy || editing !== null}>
			<i class="bx bx-bulb"></i>
			{busy ? 'Gerando…' : 'Gerar com IA'}
		</Button>
	</div>

	{#each styles as { field, label } (field)}
		<div>
			<div class="flex items-center justify-between gap-2">
				<h3 class="text-xs font-medium text-muted-foreground">{label}</h3>
				<div class="flex gap-2">
					{#if editing === field}
						<Button variant="outline" size="sm" onclick={finishEditing}>Concluir</Button>
					{:else}
						<Button variant="ghost" size="sm" onclick={() => edit(field)} disabled={busy} aria-label={`Editar citação ${label}`}>
							<i class="bx bx-edit"></i> Editar
						</Button>
						<Button variant="ghost" size="sm" onclick={() => copy(field)} disabled={!pdf[field]} aria-label={`Copiar citação ${label}`}>
							<i class="bx bx-copy"></i>
							{copied === field ? 'Copiado' : 'Copiar'}
						</Button>
					{/if}
				</div>
			</div>
			{#if editing === field}
				<textarea
					bind:this={draftEl}
					bind:value={draft}
					onblur={finishEditing}
					rows={3}
					aria-label={`Citação ${label}`}
					class="mt-1 flex w-full rounded-md border border-input bg-background px-3 py-2 text-sm shadow-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
				></textarea>
				<p class="mt-1 text-xs text-muted-foreground">Use *asteriscos* para itálico e **dois** para negrito.</p>
			{:else if pdf[field]}
				<!-- *_html vem sanitizado pelo servidor (security.RenderCitation) -->
				<p class="mt-1 text-sm break-words">{@html pdf[`${field}_html`]}</p>
			{:else}
				<p class="mt-1 text-sm text-muted-foreground">Sem citação</p>
			{/if}
		</div>
	{/each}

	{#if result}
		<div class="space-y-1 text-xs text-muted-foreground" role="status">
			<p>
				{result.source === 'crossref'
					? 'Dados conferidos no Crossref pelo DOI.'
					: 'Dados extraídos do documento pela IA: confira antes de usar.'}
			</p>
			{#if result.notice}<p>{result.notice}</p>{/if}
			{#if result.missing.length > 0}
				<p class="font-medium text-foreground">Não encontrado: {result.missing.join(', ')}.</p>
			{/if}
		</div>
	{/if}
	{#if error}<p class="text-sm text-destructive">{error}</p>{/if}
</div>
