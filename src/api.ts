// Minimal client for riddle.v1.GameService over the Connect protocol
// (unary calls as HTTP POST + JSON). It uses the generated protobuf-es
// schemas, so requests and responses are typed by proto/riddle/v1/game.proto,
// and it needs nothing but fetch, which keeps it working in Expo Go, on web
// and in release builds alike.
import { create, fromJson, toJson, type DescMethodUnary, type MessageInitShape } from "@bufbuild/protobuf";
import type { GenMessage } from "@bufbuild/protobuf/codegenv2";
import Constants from "expo-constants";
import { Platform } from "react-native";
import { Category, GameService, type GameState, type Profile } from "./gen/riddle/v1/game_pb";

const PORT = 8080;

function defaultBaseUrl() {
  const fromEnv = process.env.EXPO_PUBLIC_SERVER_URL;
  if (fromEnv) return fromEnv.replace(/\/$/, "");
  if (Platform.OS === "web" && typeof window !== "undefined") {
    return `${window.location.protocol}//${window.location.hostname}:${PORT}`;
  }
  // In development the phone loads the bundle from the computer running
  // `expo start`; the game server usually runs on that same computer.
  const host = Constants.expoConfig?.hostUri?.split(":")[0];
  return `http://${host ?? "localhost"}:${PORT}`;
}

export const DEFAULT_SERVER_URL = defaultBaseUrl();
let serverUrl = DEFAULT_SERVER_URL;

export function getServerUrl() {
  return serverUrl;
}

// Lets players point the app at another server without a new build.
export function setServerUrl(url: string | null | undefined) {
  serverUrl = normalizeServerUrl(url) || DEFAULT_SERVER_URL;
}

export function normalizeServerUrl(url: string | null | undefined) {
  let u = (url ?? "").trim().replace(/\/+$/, "");
  if (u && !/^https?:\/\//i.test(u)) u = `https://${u}`;
  return u;
}

export class ApiError extends Error {
  constructor(message: string, readonly code: string) {
    super(message);
  }
}

async function call<I extends GenMessage<any>, O extends GenMessage<any>>(
  method: DescMethodUnary<I, O>,
  input: MessageInitShape<I>,
  timeoutMs = 8000,
) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  let res: Response;
  try {
    res = await fetch(`${serverUrl}/${method.parent.typeName}/${method.name}`, {
      method: "POST",
      headers: { "Content-Type": "application/json", "Connect-Protocol-Version": "1" },
      body: JSON.stringify(toJson(method.input, create(method.input, input))),
      signal: controller.signal,
    });
  } catch {
    throw new ApiError(`Tidak bisa terhubung ke server (${serverUrl})`, "unavailable");
  } finally {
    clearTimeout(timer);
  }
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new ApiError(body.message ?? `HTTP ${res.status}`, body.code ?? "unknown");
  }
  return fromJson(method.output, body, { ignoreUnknownFields: true });
}

const m = GameService.method;

type ProfileInit = { playerId: string; name: string; avatarId: number };

export const api = {
  async join(profile: ProfileInit, category: Category): Promise<GameState> {
    const res = await call(m.joinQueue, { profile, category });
    return res.state ?? (await api.state(profile.playerId));
  },
  async createRoom(profile: ProfileInit, category: Category): Promise<GameState> {
    const res = await call(m.createRoom, { profile, category });
    return res.state ?? (await api.state(profile.playerId));
  },
  async joinRoom(profile: ProfileInit, code: string): Promise<GameState> {
    const res = await call(m.joinRoom, { profile, code });
    return res.state ?? (await api.state(profile.playerId));
  },
  async startRoom(playerId: string): Promise<GameState> {
    const res = await call(m.startRoom, { playerId });
    return res.state ?? (await api.state(playerId));
  },
  leave: (playerId: string) => call(m.leaveQueue, { playerId }),
  state: (playerId: string) => call(m.getState, { playerId }),
  answer: (playerId: string, matchId: string, questionIndex: number, choiceIndex: number) =>
    call(m.submitAnswer, { playerId, matchId, questionIndex, choiceIndex }),
};

export { Category };
export type { GameState, Profile };
