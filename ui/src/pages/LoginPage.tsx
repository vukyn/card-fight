"use client";

import { useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { Box, Button, Field, Flex, Heading, HStack, Input, Stack, Text } from "@chakra-ui/react";
import { login, register, type AuthUser } from "@/apis";
import { errorText } from "@/i18n/errors";

export interface LoginPageApi {
	login: (username: string, password: string) => Promise<AuthUser>;
	register: (username: string, password: string) => Promise<AuthUser>;
}

export interface LoginPageProps {
	/** Signed in or registered; the app moves on with this user. */
	onDone: (user: AuthUser) => void;
	/** Swapped for fakes in stories. */
	api?: LoginPageApi;
}

const REAL_API: LoginPageApi = { login, register };

type Mode = "login" | "register";

const TABS: { mode: Mode; label: string }[] = [
	{ mode: "login", label: "Đăng nhập" },
	{ mode: "register", label: "Đăng ký" },
];

/** One form with a login / register switch; the server's messages are shown as they come. */
export function LoginPage({ onDone, api = REAL_API }: LoginPageProps) {
	useTranslation();
	const [mode, setMode] = useState<Mode>("login");
	const [username, setUsername] = useState("");
	const [password, setPassword] = useState("");
	const [error, setError] = useState<unknown>();
	const [busy, setBusy] = useState(false);

	const submit = async (event: FormEvent) => {
		event.preventDefault();
		if (busy) return;
		setBusy(true);
		setError(undefined);
		try {
			const user = await (mode === "login" ? api.login : api.register)(username, password);
			onDone(user);
		} catch (failure) {
			setError(failure);
			setBusy(false);
		}
	};

	return (
		<Flex
			as="main"
			aria-label="Đăng nhập"
			minH="100dvh"
			align="center"
			justify="center"
			px="4"
			color="panel.fg"
			bgImage="radial-gradient(ellipse at center, {colors.table.felt} 0%, {colors.table.feltEdge} 100%)"
		>
			<Stack
				as="form"
				onSubmit={submit}
				gap="5"
				w="full"
				maxW="sm"
				p="8"
				rounded="2xl"
				bg="panel.bg"
				borderWidth="1px"
				borderColor="table.zoneLine"
				boxShadow="0 24px 64px rgba(0, 0, 0, 0.55)"
			>
				<Stack gap="1" textAlign="center">
					<Heading as="h1" size="2xl" fontWeight="800" letterSpacing="tight">
						Card Fight
					</Heading>
					<Text fontSize="sm" color="panel.muted">
						Đăng nhập để chơi và giữ bộ sưu tập của bạn
					</Text>
				</Stack>

				<HStack role="tablist" gap="2">
					{TABS.map((tab) => (
						<Button
							key={tab.mode}
							type="button"
							role="tab"
							aria-selected={mode === tab.mode}
							flex="1"
							variant={mode === tab.mode ? "solid" : "outline"}
							color={mode === tab.mode ? "cursor.ink" : "panel.fg"}
							bg={mode === tab.mode ? "cursor.ring" : undefined}
							onClick={() => {
								setMode(tab.mode);
								setError(undefined);
							}}
						>
							{tab.label}
						</Button>
					))}
				</HStack>

				<Field.Root required>
					<Field.Label>Tên đăng nhập</Field.Label>
					<Input value={username} onChange={(event) => setUsername(event.target.value)} autoComplete="username" autoCapitalize="none" spellCheck={false} />
				</Field.Root>
				<Field.Root required>
					<Field.Label>Mật khẩu</Field.Label>
					<Input
						type="password"
						value={password}
						onChange={(event) => setPassword(event.target.value)}
						autoComplete={mode === "login" ? "current-password" : "new-password"}
					/>
				</Field.Root>

				{error !== undefined && (
					<Box role="alert" px="3" py="2" rounded="md" borderWidth="1px" borderColor="stat.atk" bg="blackAlpha.400">
						<Text fontSize="sm" color="panel.fg">
							{errorText(error)}
						</Text>
					</Box>
				)}

				<Button type="submit" size="lg" disabled={busy} bg="cursor.ring" color="cursor.ink" fontWeight="700" _hover={{ bg: "cursor.ring" }}>
					{mode === "login" ? "Đăng nhập" : "Tạo tài khoản"}
				</Button>
			</Stack>
		</Flex>
	);
}
