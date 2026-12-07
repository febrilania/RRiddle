import { useState } from "react";
import { Image, Pressable, ScrollView, StyleSheet, Text, View } from "react-native";
import { PREMIUM_AVATARS } from "../avatars";
import { AvatarCircle, DiamondCount, GameButton, Screen, Title } from "../components/ui";
import { DIAMOND_ICON } from "../diamonds";
import type { LocalProfile } from "../storage";
import { colors } from "../theme";

type Props = {
  profile: LocalProfile;
  onBuy: (avatarId: number, price: number) => void;
  onClose: () => void;
  onBuyDiamonds: () => void;
};

export default function AvatarShopScreen({ profile, onBuy, onClose, onBuyDiamonds }: Props) {
  const [selected, setSelected] = useState<number | null>(null);
  const item = PREMIUM_AVATARS.find((a) => a.id === selected);
  const owned = item ? profile.ownedAvatars.includes(item.id) : false;
  const short = item && !owned ? item.price - profile.diamonds : 0;

  return (
    <Screen>
      <View style={s.top}>
        <Title size={26}>Avatar Shop</Title>
        <DiamondCount value={profile.diamonds} onPress={onBuyDiamonds} />
      </View>
      <ScrollView contentContainerStyle={s.grid}>
        {PREMIUM_AVATARS.map((a) => {
          const has = profile.ownedAvatars.includes(a.id);
          return (
            <Pressable
              key={a.id}
              accessibilityRole="button"
              onPress={() => setSelected(a.id)}
              style={[s.card, selected === a.id && s.cardSelected]}
            >
              <AvatarCircle id={a.id} size={64} />
              {has ? (
                <Text style={s.owned}>Dimiliki</Text>
              ) : (
                <View style={s.price}>
                  <Image source={DIAMOND_ICON} style={{ width: 22, height: 22 }} />
                  <Text style={s.priceText}>{a.price}</Text>
                </View>
              )}
            </Pressable>
          );
        })}
      </ScrollView>
      <View style={s.footer}>
        {short > 0 ? <Text style={s.note}>Diamond kurang {short}. Top up dulu, ya.</Text> : null}
        <View style={s.buttons}>
          <GameButton label="Cancel" color={colors.red} onPress={onClose} />
          <GameButton
            label={owned ? "Dimiliki" : "Buy"}
            disabled={!item || owned || short > 0}
            onPress={() => item && onBuy(item.id, item.price)}
          />
        </View>
      </View>
    </Screen>
  );
}

const s = StyleSheet.create({
  top: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", padding: 16 },
  grid: { flexDirection: "row", flexWrap: "wrap", justifyContent: "center", gap: 14, padding: 16 },
  card: {
    width: 100,
    alignItems: "center",
    gap: 12,
    paddingTop: 18,
    paddingBottom: 12,
    borderRadius: 10,
    borderWidth: 1,
    borderColor: "black",
    backgroundColor: colors.blue200,
  },
  cardSelected: { borderColor: colors.amber, borderWidth: 3 },
  price: { flexDirection: "row", alignItems: "center", gap: 4 },
  priceText: { color: colors.amber, fontWeight: "800", fontSize: 17 },
  owned: { color: colors.greenDark, fontWeight: "800" },
  footer: { padding: 16, gap: 10, alignItems: "center" },
  buttons: { flexDirection: "row", gap: 12 },
  note: { color: colors.white, fontWeight: "600" },
});
