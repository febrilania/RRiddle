import { useState } from "react";
import { Image, Pressable, ScrollView, StyleSheet, Text, View } from "react-native";
import { DiamondCount, GameButton, Screen, Title } from "../components/ui";
import { DIAMOND_PACKS, rupiah } from "../diamonds";
import { colors } from "../theme";

type Props = {
  diamonds: number;
  onPurchase: (amount: number) => void;
  onClose: () => void;
};

// Payments are not integrated yet: "Purchase" adds the diamonds directly so
// the rest of the game can be played and tested. Swap this for a real
// payment flow (e.g. Midtrans/Xendit + server-side verification) before release.
export default function BuyDiamondScreen({ diamonds, onPurchase, onClose }: Props) {
  const [selected, setSelected] = useState<number | null>(null);
  const pack = DIAMOND_PACKS.find((p) => p.id === selected);

  return (
    <Screen>
      <View style={s.top}>
        <Title size={26}>Top Up Diamond</Title>
        <DiamondCount value={diamonds} />
      </View>
      <Text style={s.demo}>Mode demo: belum ada pembayaran sungguhan, diamond langsung ditambahkan.</Text>
      <ScrollView contentContainerStyle={s.grid}>
        {DIAMOND_PACKS.map((p) => (
          <Pressable
            key={p.id}
            accessibilityRole="button"
            onPress={() => setSelected(p.id)}
            style={[s.card, selected === p.id && s.cardSelected]}
          >
            <Text style={s.amount}>{p.diamonds}</Text>
            <Image source={p.image} style={s.image} resizeMode="contain" />
            <Text style={s.price}>{rupiah(p.price)}</Text>
          </Pressable>
        ))}
      </ScrollView>
      <View style={s.buttons}>
        <GameButton label="Cancel" color={colors.red} onPress={onClose} />
        <GameButton label="Purchase" disabled={!pack} onPress={() => pack && onPurchase(pack.diamonds)} />
      </View>
    </Screen>
  );
}

const s = StyleSheet.create({
  top: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", padding: 16 },
  demo: { color: colors.white, backgroundColor: colors.card, marginHorizontal: 16, padding: 8, borderRadius: 8, textAlign: "center" },
  grid: { flexDirection: "row", flexWrap: "wrap", justifyContent: "center", gap: 14, padding: 16 },
  card: {
    width: 130,
    alignItems: "center",
    gap: 8,
    paddingVertical: 10,
    borderRadius: 10,
    borderWidth: 1,
    borderColor: "#3b82f6",
    backgroundColor: colors.blue200,
  },
  cardSelected: { borderColor: colors.amber, borderWidth: 3 },
  amount: { color: "#16a34a", fontWeight: "800", fontSize: 22 },
  image: { width: 80, height: 56 },
  price: { color: colors.amber, fontWeight: "800", fontSize: 16 },
  buttons: { flexDirection: "row", gap: 12, justifyContent: "center", padding: 16 },
});
