import { Suspense, type ReactNode } from "react";
import { renderToString } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { lazyPage } from "./lazyPage";

function Hello({ name }: { name: string }) {
	return <p>hello {name}</p>;
}

const inSuspense = (node: ReactNode) => renderToString(<Suspense fallback={<i>fallback</i>}>{node}</Suspense>);

describe("lazyPage", () => {
	it("renders a preloaded page at once, without suspending", async () => {
		const Page = lazyPage(() => Promise.resolve(Hello));
		await Page.preload();
		expect(inSuspense(<Page name="a" />)).toContain("hello <!-- -->a");
	});

	it("suspends a page whose module is not loaded yet", () => {
		const Page = lazyPage(() => new Promise<typeof Hello>(() => undefined));
		expect(inSuspense(<Page name="a" />)).toContain("fallback");
	});

	it("downloads the module once however often it is preloaded", async () => {
		const load = vi.fn(() => Promise.resolve(Hello));
		const Page = lazyPage(load);
		await Promise.all([Page.preload(), Page.preload()]);
		await Page.preload();
		expect(load).toHaveBeenCalledTimes(1);
	});

	it("tries a failed download again on the next preload", async () => {
		const load = vi.fn<() => Promise<typeof Hello>>().mockRejectedValueOnce(new Error("offline")).mockResolvedValueOnce(Hello);
		const Page = lazyPage(load);
		await expect(Page.preload()).rejects.toThrow("offline");
		await expect(Page.preload()).resolves.toBe(Hello);
		expect(load).toHaveBeenCalledTimes(2);
	});
});
