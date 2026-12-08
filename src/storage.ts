import AsyncStorage from "@react-native-async-storage/async-storage";
import { FREE_AVATARS } from "./avatars";

export type LocalProfile = {
  playerId: string;
  name: string;
  avatarId: number;
  diamonds: number;
  ownedAvatars: number[];
  // Match ids whose diamond reward was already added, so a reward is only
  // counted once even if the result screen is shown again.
  claimedMatches: string[];
};

const KEY = "rriddle.profile.v1";
const STARTING_DIAMONDS = 100;

function randomId() {
  const hex = "0123456789abcdef";
  let s = "";
  for (let i = 0; i < 32; i++) s += hex[Math.floor(Math.random() * 16)];
  return s;
}

export function newProfile(): LocalProfile {
  return {
    playerId: randomId(),
    name: "",
    avatarId: 0,
    diamonds: STARTING_DIAMONDS,
    ownedAvatars: [...FREE_AVATARS],
    claimedMatches: [],
  };
}

export async function loadProfile(): Promise<LocalProfile | null> {
  try {
    const raw = await AsyncStorage.getItem(KEY);
    if (!raw) return null;
    return { ...newProfile(), ...JSON.parse(raw) };
  } catch {
    return null;
  }
}

export async function saveProfile(p: LocalProfile) {
  try {
    await AsyncStorage.setItem(KEY, JSON.stringify({ ...p, claimedMatches: p.claimedMatches.slice(-50) }));
  } catch {
    // Storage is best effort; the game still works for this session.
  }
}

const SERVER_KEY = "rriddle.server.v1";

export async function loadServerUrl(): Promise<string | null> {
  try {
    return await AsyncStorage.getItem(SERVER_KEY);
  } catch {
    return null;
  }
}

export async function saveServerUrl(url: string) {
  try {
    if (url) await AsyncStorage.setItem(SERVER_KEY, url);
    else await AsyncStorage.removeItem(SERVER_KEY);
  } catch {
    // best effort
  }
}
