<script lang="ts">
	import type { ArrRequestResponse, Media } from "@/types";
	import { onMount } from "svelte";
	import Modal from "../Modal.svelte";
	import Spinner from "../Spinner.svelte";
	import { req } from "../util/api";
	import { ReqerError } from "../util/fetch";
	import { notify } from "../util/notify";
	import ArrRequestButton from "./ArrRequestButton.svelte";
	import RequestMovie from "./RequestMovie.svelte";
	import RequestShow from "./RequestShow.svelte";

	/**
	 * Request content straight from a poster, without opening its page.
	 * Shows the existing request if there is one, otherwise the same
	 * request modal the movie/show page uses.
	 */
	interface Props {
		media: Media;
		type: "movie" | "tv";
		tmdbId: number;
		onClose: () => void;
	}

	let { media, type, tmdbId, onClose }: Props = $props();

	// Content for the request modal. For shows we need the full details,
	// because the request modal lists its seasons (posters don't have them).
	let content: Media | undefined = $state();
	let existingRequest: ArrRequestResponse | undefined = $state();

	const arr = type === "movie" ? "rad" : "son";

	/**
	 * If the content was removed from radarr/sonarr, the info endpoint
	 * deletes the request and responds 404 "request deleted" (same check
	 * ArrRequestButton does). Then the content can be requested again.
	 */
	async function requestWasDeleted(r: ArrRequestResponse) {
		if (
			!r.arrId ||
			(r.status !== "APPROVED" &&
				r.status !== "AUTO_APPROVED" &&
				r.status !== "FOUND")
		) {
			return false;
		}
		try {
			await req.get(`/arr/${arr}/info/${r.id}`);
			return false;
		} catch (err) {
			return (
				ReqerError.withBody(err) &&
				err.response?.status === 404 &&
				err.hasErrorInBody() &&
				err.body.error === "request deleted"
			);
		}
	}

	onMount(async () => {
		try {
			const existing = await req.get<ArrRequestResponse>(
				`/arr/${arr}/request/${tmdbId}`,
			);
			if (existing?.id && !(await requestWasDeleted(existing))) {
				existingRequest = existing;
				return;
			}
			// Only load show details when we'll show the request modal.
			const details =
				type === "tv" ? await req.get<Media>(`/content/tv/${tmdbId}`) : media;
			if (!details) {
				throw new Error("no content details");
			}
			content = details;
		} catch (err) {
			console.error("PosterRequest: failed to load!", err);
			notify({ text: "Failed to load request details", type: "error" });
			onClose();
		}
	});
</script>

{#if content}
	{#if type === "movie"}
		<RequestMovie {content} onClose={() => onClose()} />
	{:else}
		<RequestShow {content} onClose={() => onClose()} />
	{/if}
{:else}
	<Modal title="Request" desc={media.name} maxWidth="700px" {onClose}>
		<div class="ctr">
			{#if existingRequest}
				<span>Already requested on {existingRequest.serverName}.</span>
				<ArrRequestButton {type} {tmdbId} openRequestModal={() => {}} />
			{:else}
				<Spinner />
			{/if}
		</div>
	</Modal>
{/if}

<style lang="scss">
	.ctr {
		display: flex;
		flex-flow: column;
		align-items: center;
		gap: 10px;
	}
</style>
