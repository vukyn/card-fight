import { lazy, useState, type ComponentType } from "react";

/**
 * A page in its own chunk. `preload` starts the download ahead of the first render; a page whose
 * module is already in renders it directly, so it never suspends. A suspended page is revealed no
 * sooner than React's fallback throttle (300 ms) allows, even when its chunk arrives at once.
 */
export function lazyPage<P extends object>(load: () => Promise<ComponentType<P>>) {
	let loaded: ComponentType<P> | undefined;
	let pending: Promise<ComponentType<P>> | undefined;
	const preload = () =>
		(pending ??= load().then(
			(component) => (loaded = component),
			(failure: unknown) => {
				// A failed download is tried again by the next caller.
				pending = undefined;
				throw failure;
			},
		));
	const Lazy = lazy(() => preload().then((component) => ({ default: component })));
	function Page(props: P) {
		// Chosen once per mount: switching between the two later would remount the page.
		const [Component] = useState<ComponentType<P>>(() => loaded ?? Lazy);
		return <Component {...props} />;
	}
	return Object.assign(Page, { preload });
}
