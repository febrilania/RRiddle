import { AntDesign } from "@expo/vector-icons";
import { Pressable, ScrollView, StyleSheet, Text, View } from "react-native";
import { categoryLabel } from "../categories";
import { GameButton, PlayerRow, Screen, Title } from "../components/ui";
import type { Room } from "../gen/riddle/v1/game_pb";
import { colors } from "../theme";

type Props = { room: Room; me: string; onStart: () => void; onLeave: () => void; starting: boolean; error?: string | null };

export default function RoomScreen({ room, me, onStart, onLeave, starting, error }: Props) {
  const isHost = room.hostId === me;
  const enough = room.players.length >= room.minPlayers;
  return (
    <Screen>
      <View style={s.top}>
        <Text style={s.category}>{categoryLabel(room.category)}</Text>
        <Pressable accessibilityRole="button" accessibilityLabel="Keluar dari room" onPress={onLeave} hitSlop={12} style={{ padding: 12 }}>
          <AntDesign name="close-circle" size={28} color={colors.white} />
        </Pressable>
      </View>
      <ScrollView contentContainerStyle={s.body}>
        <Text style={s.label}>Kode Room</Text>
        <Text style={s.code} selectable accessibilityLabel={`Kode room ${room.code.split("").join(" ")}`}>
          {room.code}
        </Text>
        <Text style={s.hint}>Bagikan kode ini ke temanmu.</Text>
        <Title size={22}>
          Pemain {room.players.length}/{room.maxPlayers}
        </Title>
        <View style={s.list}>
          {room.players.map((p) => (
            <PlayerRow
              key={p.id}
              name={`${p.name}${p.id === me ? " (kamu)" : ""}${p.id === room.hostId ? " 👑" : ""}`}
              avatarId={p.avatarId}
              highlight={p.id === me}
            />
          ))}
        </View>
        {error ? <Text style={s.error}>{error}</Text> : null}
        {isHost ? (
          <GameButton
            label={enough ? "MULAI" : `Tunggu minimal ${room.minPlayers} pemain`}
            big={enough}
            onPress={onStart}
            disabled={!enough}
            loading={starting}
            style={s.start}
          />
        ) : (
          <Text style={s.wait}>Menunggu host memulai permainan…</Text>
        )}
      </ScrollView>
    </Screen>
  );
}

const s = StyleSheet.create({
  top: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", paddingLeft: 16, paddingRight: 6 },
  category: { color: colors.white, backgroundColor: colors.card, paddingHorizontal: 12, paddingVertical: 4, borderRadius: 999, fontWeight: "700", overflow: "hidden" },
  body: { alignItems: "center", gap: 10, paddingHorizontal: 24, paddingBottom: 24 },
  label: { color: colors.muted, fontWeight: "700", marginTop: 8 },
  code: { color: colors.amberLight, fontSize: 56, fontWeight: "900", letterSpacing: 10 },
  hint: { color: colors.muted, marginBottom: 8 },
  list: { width: "100%", maxWidth: 320, gap: 10, marginVertical: 8 },
  start: { width: 300 },
  wait: { color: colors.white, fontWeight: "700", fontSize: 16, marginTop: 8 },
  error: { color: colors.white, backgroundColor: "rgba(239,68,68,0.85)", padding: 10, borderRadius: 8, textAlign: "center" },
});
