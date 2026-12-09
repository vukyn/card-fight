import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";
import { ApiError } from "@/apis";
import { uiLangStory } from "@/fixtures";
import { setUiLanguage } from "@/i18n";
import { LoginPage } from "@/pages";

const onDone = fn();
const login = fn(async (username: string) => ({ username }));
const register = fn(async (username: string) => ({ username }));
const api = { login, register };

const meta = {
	title: "Pages/LoginPage",
	component: LoginPage,
	args: { onDone, api },
	beforeEach: () => {
		onDone.mockClear();
		login.mockClear();
		register.mockClear();
	},
} satisfies Meta<typeof LoginPage>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Login tab: Enter in the password field submits once. */
export const Empty: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("tab", { name: "Đăng nhập", selected: true })).toBeVisible();
		await userEvent.type(canvas.getByLabelText("Tên đăng nhập"), "vu");
		await userEvent.type(canvas.getByLabelText("Mật khẩu"), "secret{Enter}");
		await waitFor(() => expect(onDone).toHaveBeenCalledWith({ username: "vu" }));
		await expect(login).toHaveBeenCalledTimes(1);
		await expect(login).toHaveBeenCalledWith("vu", "secret");
	},
};

/** The register tab creates the account. */
export const RegisterTab: Story = {
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(canvas.getByRole("tab", { name: "Đăng ký" }));
		await userEvent.type(canvas.getByLabelText("Tên đăng nhập"), "mai");
		await userEvent.type(canvas.getByLabelText("Mật khẩu"), "secret");
		await userEvent.click(canvas.getByRole("button", { name: "Tạo tài khoản" }));
		await waitFor(() => expect(onDone).toHaveBeenCalledWith({ username: "mai" }));
		await expect(register).toHaveBeenCalledWith("mai", "secret");
		await expect(login).not.toHaveBeenCalled();
	},
};

/** The server's message shows inline and the typed username stays. */
export const WrongPassword: Story = {
	args: { api: { ...api, login: fn(async () => Promise.reject(new Error("Sai tên đăng nhập hoặc mật khẩu"))) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.type(canvas.getByLabelText("Tên đăng nhập"), "vu");
		await userEvent.type(canvas.getByLabelText("Mật khẩu"), "nope{Enter}");
		await expect(await canvas.findByRole("alert")).toHaveTextContent("Sai tên đăng nhập hoặc mật khẩu");
		await expect(canvas.getByLabelText("Tên đăng nhập")).toHaveValue("vu");
		await expect(onDone).not.toHaveBeenCalled();
	},
};

/** The button is disabled while the request is in flight. */
export const Busy: Story = {
	args: { api: { ...api, login: fn(() => new Promise<{ username: string }>(() => undefined)) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.type(canvas.getByLabelText("Tên đăng nhập"), "vu");
		await userEvent.type(canvas.getByLabelText("Mật khẩu"), "secret{Enter}");
		await waitFor(() => expect(canvas.getByRole("button", { name: /Đăng nhập/ })).toBeDisabled());
	},
};

/** A taken name: the 409 text on the register tab. */
export const Taken: Story = {
	args: { api: { ...api, register: fn(async () => Promise.reject(new Error("Tên đăng nhập đã tồn tại"))) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.click(canvas.getByRole("tab", { name: "Đăng ký" }));
		await userEvent.type(canvas.getByLabelText("Tên đăng nhập"), "vu");
		await userEvent.type(canvas.getByLabelText("Mật khẩu"), "secret{Enter}");
		await expect(await canvas.findByRole("alert")).toHaveTextContent("Tên đăng nhập đã tồn tại");
		await expect(canvas.getByLabelText("Tên đăng nhập")).toHaveValue("vu");
	},
};

/** A refused login keeps its error object: the inline text follows the interface language. */
export const ErrorFollowsUiLanguage: Story = {
	args: { api: { ...api, login: fn(async () => Promise.reject(new ApiError("Sai tên đăng nhập hoặc mật khẩu", 401, "bad_credentials"))) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await userEvent.type(canvas.getByLabelText("Tên đăng nhập"), "vu");
		await userEvent.type(canvas.getByLabelText("Mật khẩu"), "nope{Enter}");
		await expect(await canvas.findByRole("alert")).toHaveTextContent("Sai tên đăng nhập hoặc mật khẩu");
		setUiLanguage("en");
		await waitFor(() => expect(canvas.getByRole("alert")).toHaveTextContent("Wrong username or password"));
	},
};

/** The whole page in English; a refused login shows the English text of the server's error code. */
export const English: Story = {
	beforeEach: uiLangStory("en"),
	args: { api: { ...api, login: fn(async () => Promise.reject(new ApiError("Sai tên đăng nhập hoặc mật khẩu", 401, "bad_credentials"))) } },
	play: async ({ canvasElement }) => {
		const canvas = within(canvasElement);
		await expect(canvas.getByRole("tab", { name: "Log in" })).toBeVisible();
		await expect(canvas.getByRole("tab", { name: "Register" })).toBeVisible();
		await userEvent.type(canvas.getByLabelText("Username"), "vu");
		await userEvent.type(canvas.getByLabelText("Password"), "nope{Enter}");
		await expect(await canvas.findByRole("alert")).toHaveTextContent("Wrong username or password");
	},
};
