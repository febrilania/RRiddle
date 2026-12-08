import { AntDesign } from "@expo/vector-icons";
import { useState } from "react";
import { Pressable, StyleSheet, Text, TextInput, View } from "react-native";
import CategoryPicker from "../components/CategoryPicker";
import { GameButton, Screen, Title } from "../components/ui";
import type { Category } from "../gen/riddle/v1/game_pb";
import { colors } from "../theme";

type Props = {
  category: Category;
  onCategory: (c: Category) => void;
  onCreate: () => void;
  onJoin: (code: string) => void;
  onClose: () => void;
  busy: "create" | "join" | null;
  error?: string | null;
};

export default function RoomMenuScreen({ category, onCategory, onCreate, onJoin, onClose, busy, error }: Props) {
  const [code, setCode] = useState("");
  const clean = code.replace(/[^a-zA-Z0-9]/g, "").toUpperCase().slice(0, 5);
  return (
    <Screen>
      <View style={s.top}>
        <Pressable accessibilityRole="button" accessibilityLabel="Kembali" onPress={onClose} hitSlop={12} style={{ padding: 12 }}>
          <AntDesign name="arrow-left" size={28} color={colors.white} />
        </Pressable>
      </View>
      <View style={s.body}>
        <Title size={30}>Room Privat</Title>
        <Text style={s.hint}>Main bareng teman pakai kode room. Tanpa bot, minimal 2 pemain.</Text>

        <View style={s.card}>
          <Text style={s.cardTitle}>Buat room baru</Text>
          <CategoryPicker value={category} onChange={onCategory} />
          <GameButton label="Buat Room" color={colors.amber} onPress={onCreate} loading={busy === "create"} disabled={busy === "join"} style={s.btn} />
        </View>

        <View style={s.card}>
          <Text style={s.cardTitle}>Gabung pakai kode</Text>
          <TextInput
            value={clean}
            onChangeText={setCode}
            placeholder="KODE"
            placeholderTextColor="rgba(255,255,255,0.4)"
            autoCapitalize="characters"
            autoCorrect={false}
            maxLength={5}
            style={s.input}
            accessibilityLabel="Kode room"
            onSubmitEditing={() => clean.length === 5 && onJoin(clean)}
          />
          <GameButton
            label="Gabung"
            onPress={() => onJoin(clean)}
            disabled={clean.length !== 5 || busy === "create"}
            loading={busy === "join"}
            style={s.btn}
          />
        </View>
        {error ? <Text style={s.error}>{error}</Text> : null}
      </View>
    </Screen>
  );
}

const s = StyleSheet.create({
  top: { flexDirection: "row", padding: 6 },
  body: { flex: 1, alignItems: "center", paddingHorizontal: 24, gap: 16 },
  hint: { color: colors.muted, textAlign: "center" },
  card: { backgroundColor: colors.card, borderRadius: 16, padding: 16, gap: 12, alignItems: "center", width: "100%", maxWidth: 340 },
  cardTitle: { color: colors.white, fontWeight: "800", fontSize: 18 },
  btn: { width: 300 },
  input: {
    width: 300,
    textAlign: "center",
    fontSize: 32,
    fontWeight: "900",
    letterSpacing: 8,
    color: colors.white,
    borderWidth: 2,
    borderColor: colors.border,
    borderRadius: 12,
    paddingVertical: 8,
  },
  error: { color: colors.white, backgroundColor: "rgba(239,68,68,0.85)", padding: 10, borderRadius: 8, textAlign: "center" },
});
