import { Image, ScrollView, StyleSheet, Text, View } from "react-native";
import { AvatarCircle, DiamondCount, GameButton, PlayerRow, Screen, Title } from "../components/ui";
import type { Match, Player } from "../gen/riddle/v1/game_pb";
import { colors } from "../theme";

const STAND = require("../../assets/stand.png");
const STAND_W = 320;
const STAND_H = (STAND_W * 331) / 397;

// Column centres and tops of the podium image (2nd, 1st, 3rd), as fractions.
const SPOTS = [
  { rank: 2, x: 0.155, top: 0.31 },
  { rank: 1, x: 0.5, top: 0.0 },
  { rank: 3, x: 0.843, top: 0.435 },
];

type Props = { match: Match; me: string; diamonds: number; onPlayAgain: () => void; playAgainLabel?: string; onHome: () => void; busy?: boolean };

export default function ResultScreen({ match, me, diamonds, onPlayAgain, playAgainLabel = "Main Lagi", onHome, busy }: Props) {
  const sorted = [...match.players].sort((a, b) => a.rank - b.rank || b.score - a.score);
  const mine = sorted.find((p) => p.id === me);
  const won = mine?.rank === 1;
  // Podium places by position in the ranking, so ties still fill all three spots.
  const podium: (Player | undefined)[] = [sorted[1], sorted[0], sorted[2]];
  const AV = 56;

  return (
    <Screen>
      <ScrollView contentContainerStyle={s.body}>
        <Title size={30}>{won ? "Kamu Juara! 🎉" : mine?.left ? "Kamu keluar dari game" : "Better luck next time"}</Title>
        {mine && !mine.left ? (
          <Text style={s.sub}>
            Peringkat {mine.rank} dari {match.players.length} · {mine.score} poin
          </Text>
        ) : null}

        <View style={{ width: STAND_W, height: STAND_H + AV + 24, marginTop: 8 }}>
          {SPOTS.map((spot, i) => {
            const p = podium[i];
            if (!p) return null;
            return (
              <View key={spot.rank} style={[s.spot, { left: spot.x * STAND_W - 40, top: spot.top * STAND_H }]}>
                <AvatarCircle id={p.avatarId} size={AV} ring={p.id === me ? colors.amberLight : colors.white} />
                <Text style={s.spotName} numberOfLines={1}>
                  {p.name}
                </Text>
              </View>
            );
          })}
          <Image source={STAND} style={{ width: STAND_W, height: STAND_H, position: "absolute", bottom: 0 }} />
        </View>

        <View style={s.board}>
          {sorted.map((p) => (
            <PlayerRow
              key={p.id}
              name={`${p.rank}. ${p.id === me ? `${p.name} (kamu)` : p.name}${p.bot ? " 🤖" : ""}`}
              avatarId={p.avatarId}
              highlight={p.id === me}
              dim={p.left}
              right={<Text style={s.score}>{p.score}</Text>}
            />
          ))}
        </View>

        {match.rewardDiamonds > 0 ? (
          <View style={s.reward}>
            <Text style={s.rewardText}>Hadiah +{match.rewardDiamonds}</Text>
            <DiamondCount value={diamonds} />
          </View>
        ) : null}

        <View style={s.buttons}>
          <GameButton label="Beranda" color={colors.purple} onPress={onHome} />
          <GameButton label={playAgainLabel} onPress={onPlayAgain} loading={busy} />
        </View>
      </ScrollView>
    </Screen>
  );
}

const s = StyleSheet.create({
  body: { alignItems: "center", padding: 16, gap: 10 },
  sub: { color: colors.white, fontSize: 16, fontWeight: "600" },
  spot: { position: "absolute", width: 80, alignItems: "center", gap: 2 },
  spotName: { color: colors.white, fontWeight: "800", fontSize: 13, maxWidth: 80 },
  board: { width: "100%", maxWidth: 350, gap: 6, backgroundColor: colors.white, padding: 12, borderRadius: 6 },
  score: { color: colors.white, fontWeight: "800", fontSize: 17 },
  reward: { flexDirection: "row", alignItems: "center", gap: 10, marginTop: 6 },
  rewardText: { color: colors.white, fontWeight: "800", fontSize: 18 },
  buttons: { flexDirection: "row", gap: 12, marginTop: 8 },
});
