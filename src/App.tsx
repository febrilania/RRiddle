import { StatusBar } from "expo-status-bar";
import { useCallback, useEffect, useState } from "react";
import { ActivityIndicator, BackHandler } from "react-native";
import { SafeAreaProvider } from "react-native-safe-area-context";
import { api, ApiError, Category, normalizeServerUrl, setServerUrl } from "./api";
import { Screen } from "./components/ui";
import type { GameState } from "./gen/riddle/v1/game_pb";
import AvatarShopScreen from "./screens/AvatarShopScreen";
import BuyDiamondScreen from "./screens/BuyDiamondScreen";
import GameScreen from "./screens/GameScreen";
import HomeScreen from "./screens/HomeScreen";
import ProfileScreen from "./screens/ProfileScreen";
import RoomMenuScreen from "./screens/RoomMenuScreen";
import { loadProfile, loadServerUrl, newProfile, saveProfile, saveServerUrl, type LocalProfile } from "./storage";
import { colors } from "./theme";

type Route = "profile" | "home" | "shop" | "diamonds" | "room" | "game";

export default function App() {
  const [profile, setProfile] = useState<LocalProfile | null>(null);
  const [route, setRoute] = useState<Route>("home");
  const [game, setGame] = useState<GameState | null>(null);
  const [joining, setJoining] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [customServer, setCustomServer] = useState("");
  const [category, setCategory] = useState<Category>(Category.GENERAL);
  const [roomBusy, setRoomBusy] = useState<"create" | "join" | null>(null);
  const [roomError, setRoomError] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([loadProfile(), loadServerUrl()]).then(([p, server]) => {
      setCustomServer(server ?? "");
      setServerUrl(server);
      const loaded = p ?? newProfile();
      setProfile(loaded);
      setRoute(loaded.name ? "home" : "profile");
    });
  }, []);

  const update = useCallback((fn: (p: LocalProfile) => LocalProfile) => {
    setProfile((prev) => {
      if (!prev) return prev;
      const next = fn(prev);
      saveProfile(next);
      return next;
    });
  }, []);

  // Android back button on the menu screens returns home.
  useEffect(() => {
    if (route === "home" || route === "game" || !profile?.name) return;
    const sub = BackHandler.addEventListener("hardwareBackPress", () => {
      setRoute("home");
      return true;
    });
    return () => sub.remove();
  }, [route, profile?.name]);

  const onReward = useCallback(
    (matchId: string, diamonds: number) =>
      update((p) =>
        p.claimedMatches.includes(matchId)
          ? p
          : { ...p, diamonds: p.diamonds + diamonds, claimedMatches: [...p.claimedMatches, matchId] },
      ),
    [update],
  );

  const exitGame = useCallback(() => {
    setGame(null);
    setRoute("home");
  }, []);

  if (!profile) {
    return (
      <SafeAreaProvider>
        <Screen style={{ alignItems: "center", justifyContent: "center" }}>
          <ActivityIndicator color={colors.white} size="large" />
        </Screen>
      </SafeAreaProvider>
    );
  }

  const me = { playerId: profile.playerId, name: profile.name, avatarId: profile.avatarId };

  const enterRoom = async (kind: "create" | "join", code = "") => {
    setRoomError(null);
    setRoomBusy(kind);
    try {
      const st = kind === "create" ? await api.createRoom(me, category) : await api.joinRoom(me, code);
      setGame(st);
      setRoute("game");
    } catch (e) {
      setRoomError(e instanceof ApiError ? e.message : "Gagal masuk ke room");
    } finally {
      setRoomBusy(null);
    }
  };

  const play = async () => {
    setError(null);
    setJoining(true);
    try {
      const st = await api.join(me, category);
      setGame(st);
      setRoute("game");
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Gagal masuk ke antrean");
    } finally {
      setJoining(false);
    }
  };

  let screen;
  switch (route) {
    case "profile":
      screen = (
        <ProfileScreen
          profile={profile}
          serverUrl={customServer}
          onSave={(name, avatarId, server) => {
            const url = normalizeServerUrl(server);
            setCustomServer(url);
            setServerUrl(url);
            saveServerUrl(url);
            update((p) => ({ ...p, name, avatarId }));
            setRoute("home");
          }}
          onCancel={profile.name ? () => setRoute("home") : undefined}
          onOpenShop={profile.name ? () => setRoute("shop") : undefined}
        />
      );
      break;
    case "shop":
      screen = (
        <AvatarShopScreen
          profile={profile}
          onClose={() => setRoute("home")}
          onBuyDiamonds={() => setRoute("diamonds")}
          onBuy={(id, price) =>
            update((p) =>
              p.diamonds < price || p.ownedAvatars.includes(id)
                ? p
                : { ...p, diamonds: p.diamonds - price, ownedAvatars: [...p.ownedAvatars, id], avatarId: id },
            )
          }
        />
      );
      break;
    case "diamonds":
      screen = (
        <BuyDiamondScreen
          diamonds={profile.diamonds}
          onClose={() => setRoute("home")}
          onPurchase={(n) => {
            update((p) => ({ ...p, diamonds: p.diamonds + n }));
            setRoute("home");
          }}
        />
      );
      break;
    case "room":
      screen = (
        <RoomMenuScreen
          category={category}
          onCategory={setCategory}
          onCreate={() => enterRoom("create")}
          onJoin={(code) => enterRoom("join", code)}
          onClose={() => setRoute("home")}
          busy={roomBusy}
          error={roomError}
        />
      );
      break;
    case "game":
      screen = game ? <GameScreen profile={profile} initial={game} onExit={exitGame} onReward={onReward} /> : null;
      break;
    default:
      screen = (
        <HomeScreen
          profile={profile}
          onPlay={play}
          onRoom={() => {
            setRoomError(null);
            setRoute("room");
          }}
          category={category}
          onCategory={setCategory}
          joining={joining}
          error={error}
          onEditProfile={() => setRoute("profile")}
          onAvatarShop={() => setRoute("shop")}
          onBuyDiamonds={() => setRoute("diamonds")}
        />
      );
  }

  return (
    <SafeAreaProvider>
      <StatusBar style="light" />
      {screen}
    </SafeAreaProvider>
  );
}
