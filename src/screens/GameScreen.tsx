import { useCallback, useEffect, useRef, useState } from "react";
import { ActivityIndicator, BackHandler, StyleSheet, Text } from "react-native";
import { api, ApiError } from "../api";
import { GameButton, Screen, Title } from "../components/ui";
import { Phase, Status, type GameState } from "../gen/riddle/v1/game_pb";
import type { LocalProfile } from "../storage";
import { colors } from "../theme";
import FindOppScreen from "./FindOppScreen";
import QuizScreen from "./QuizScreen";
import ResultScreen from "./ResultScreen";
import RoomScreen from "./RoomScreen";

type Props = {
  profile: LocalProfile;
  initial: GameState;
  onExit: () => void;
  onReward: (matchId: string, diamonds: number) => void;
};

const POLL_MS = 400;

// Drives one trip through matchmaking → quiz → results by polling GetState.
export default function GameScreen({ profile, initial, onExit, onReward }: Props) {
  const me = profile.playerId;
  const [state, setState] = useState<GameState>(initial);
  const [offline, setOffline] = useState(false);
  const [pending, setPending] = useState<{ key: string; choice: number } | null>(null);
  const [rejoining, setRejoining] = useState(false);
  const [starting, setStarting] = useState(false);
  const [roomError, setRoomError] = useState<string | null>(null);
  const alive = useRef(true);

  useEffect(() => {
    alive.current = true;
    let timer: ReturnType<typeof setTimeout>;
    let failures = 0;
    const poll = async () => {
      try {
        const next = await api.state(me);
        if (!alive.current) return;
        failures = 0;
        setOffline(false);
        setState(next);
      } catch {
        failures++;
        if (alive.current && failures >= 3) setOffline(true);
      }
      if (alive.current) timer = setTimeout(poll, POLL_MS);
    };
    timer = setTimeout(poll, POLL_MS);
    return () => {
      alive.current = false;
      clearTimeout(timer);
    };
  }, [me]);

  const match = state.match;
  useEffect(() => {
    if (state.status === Status.FINISHED && match && match.rewardDiamonds > 0) {
      onReward(match.id, match.rewardDiamonds);
    }
  }, [state.status, match?.id, match?.rewardDiamonds, onReward]);

  const leave = useCallback(() => {
    api.leave(me).catch(() => {});
    onExit();
  }, [me, onExit]);

  useEffect(() => {
    const sub = BackHandler.addEventListener("hardwareBackPress", () => {
      leave();
      return true;
    });
    return () => sub.remove();
  }, [leave]);

  const answer = (choice: number) => {
    if (!match) return;
    const key = `${match.id}:${match.questionIndex}`;
    setPending({ key, choice });
    api.answer(me, match.id, match.questionIndex, choice).catch(() => setPending(null));
  };

  const startRoom = async () => {
    setRoomError(null);
    setStarting(true);
    try {
      setState(await api.startRoom(me));
    } catch (e) {
      setRoomError(e instanceof ApiError ? e.message : "Gagal memulai");
    } finally {
      setStarting(false);
    }
  };

  // Room matches go back to the same room; public ones queue again in the
  // same category.
  const playAgain = async () => {
    if (!match) return;
    setRejoining(true);
    const who = { playerId: me, name: profile.name, avatarId: profile.avatarId };
    try {
      setState(match.roomCode ? await api.joinRoom(who, match.roomCode) : await api.join(who, match.category));
    } catch (e) {
      if (e instanceof ApiError && e.code === "not_found") {
        onExit(); // the room is gone
        return;
      }
      setOffline(e instanceof ApiError && e.code === "unavailable");
    } finally {
      setRejoining(false);
    }
  };

  if (offline) {
    return (
      <Screen style={s.center}>
        <ActivityIndicator color={colors.white} size="large" />
        <Title size={22}>Koneksi ke server terputus</Title>
        <Text style={s.text}>Mencoba menyambung lagi…</Text>
        <GameButton label="Kembali ke Beranda" color={colors.red} onPress={leave} />
      </Screen>
    );
  }

  if (state.status === Status.IN_ROOM && state.room) {
    return <RoomScreen room={state.room} me={me} onStart={startRoom} onLeave={leave} starting={starting} error={roomError} />;
  }

  if (state.status === Status.SEARCHING && state.lobby) {
    return <FindOppScreen lobby={state.lobby} me={me} onCancel={leave} />;
  }

  if (state.status === Status.PLAYING && match && match.phase !== Phase.FINISHED) {
    const key = `${match.id}:${match.questionIndex}`;
    return (
      <QuizScreen
        match={match}
        me={me}
        pendingChoice={pending?.key === key ? pending.choice : null}
        onAnswer={answer}
        onQuit={leave}
      />
    );
  }

  if (state.status === Status.FINISHED && match) {
    return (
      <ResultScreen
        match={match}
        me={me}
        diamonds={profile.diamonds}
        onPlayAgain={playAgain}
        playAgainLabel={match.roomCode ? "Kembali ke Room" : "Main Lagi"}
        onHome={onExit}
        busy={rejoining}
      />
    );
  }

  // IDLE: the server no longer knows this player (e.g. it restarted).
  return (
    <Screen style={s.center}>
      <Title size={22}>Pertandingan tidak ditemukan</Title>
      <Text style={s.text}>Server mungkin baru saja dimulai ulang.</Text>
      <GameButton label="Kembali ke Beranda" onPress={onExit} />
    </Screen>
  );
}

const s = StyleSheet.create({
  center: { alignItems: "center", justifyContent: "center", gap: 14, padding: 24 },
  text: { color: colors.white, fontSize: 16, textAlign: "center" },
});
