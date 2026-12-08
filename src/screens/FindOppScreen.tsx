import { AntDesign } from "@expo/vector-icons";
import { Image, Pressable, ScrollView, StyleSheet, Text, View } from "react-native";
import { categoryLabel } from "../categories";
import { LOGO, PlayerRow, Screen, Title } from "../components/ui";
import type { Lobby } from "../gen/riddle/v1/game_pb";
import { colors } from "../theme";
import { useCountdown } from "../useCountdown";

type Props = { lobby: Lobby; me: string; onCancel: () => void };

export default function FindOppScreen({ lobby, me, onCancel }: Props) {
  const ms = useCountdown(lobby.remainingMs, lobby.players.length);
  const empty = Math.max(0, lobby.capacity - lobby.players.length);
  return (
    <Screen>
      <View style={s.top}>
        <Image source={LOGO} style={s.logo} resizeMode="contain" />
        <Pressable accessibilityRole="button" accessibilityLabel="Batal mencari lawan" onPress={onCancel} hitSlop={12} style={{ padding: 12 }}>
          <AntDesign name="close-circle" size={28} color={colors.white} />
        </Pressable>
      </View>
      <ScrollView contentContainerStyle={s.body}>
        <Text style={s.timer}>{Math.ceil(ms / 1000)}</Text>
        <Title size={30}>Finding Opponent</Title>
        <Text style={s.category}>{categoryLabel(lobby.category)}</Text>
        <Title size={30}>
          {lobby.players.length}/{lobby.capacity}
        </Title>
        <View style={s.list}>
          {lobby.players.map((p) => (
            <PlayerRow key={p.id} name={p.id === me ? `${p.name} (kamu)` : p.name} avatarId={p.avatarId} highlight={p.id === me} />
          ))}
          {Array.from({ length: empty }, (_, i) => (
            <View key={i} style={s.slot}>
              <Text style={s.slotText}>Menunggu pemain…</Text>
            </View>
          ))}
        </View>
        <Text style={s.hint}>Kursi yang masih kosong saat waktu habis akan diisi bot.</Text>
      </ScrollView>
    </Screen>
  );
}

const s = StyleSheet.create({
  top: { flexDirection: "row", justifyContent: "space-between", alignItems: "flex-start", padding: 10 },
  logo: { width: 80, height: 65 },
  body: { alignItems: "center", gap: 10, paddingHorizontal: 24, paddingBottom: 24 },
  timer: { fontSize: 72, fontWeight: "900", color: colors.amber },
  list: { width: "100%", maxWidth: 320, gap: 10, marginTop: 8 },
  slot: {
    borderColor: "rgba(255,255,255,0.5)",
    borderWidth: 2,
    borderStyle: "dashed",
    borderRadius: 6,
    height: 60,
    justifyContent: "center",
    alignItems: "center",
  },
  slotText: { color: colors.muted, fontWeight: "600" },
  hint: { color: colors.muted, marginTop: 8, textAlign: "center" },
  category: { color: colors.white, backgroundColor: colors.card, paddingHorizontal: 12, paddingVertical: 4, borderRadius: 999, fontWeight: "700", overflow: "hidden" },
});
