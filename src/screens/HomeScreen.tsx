import { Image, Pressable, StyleSheet, Text, View } from "react-native";
import CategoryPicker from "../components/CategoryPicker";
import { AvatarCircle, DiamondCount, GameButton, LOGO, Screen, Title } from "../components/ui";
import type { Category } from "../gen/riddle/v1/game_pb";
import type { LocalProfile } from "../storage";
import { colors } from "../theme";

type Props = {
  profile: LocalProfile;
  onPlay: () => void;
  onRoom: () => void;
  category: Category;
  onCategory: (c: Category) => void;
  onEditProfile: () => void;
  onAvatarShop: () => void;
  onBuyDiamonds: () => void;
  error?: string | null;
  joining?: boolean;
};

export default function HomeScreen({ profile, onPlay, onRoom, category, onCategory, onEditProfile, onAvatarShop, onBuyDiamonds, error, joining }: Props) {
  return (
    <Screen>
      <View style={s.top}>
        <Pressable accessibilityRole="button" accessibilityLabel="Ubah profil" onPress={onEditProfile} style={s.me}>
          <AvatarCircle id={profile.avatarId} size={48} ring={colors.white} />
          <Text style={s.name} numberOfLines={1}>
            {profile.name}
          </Text>
        </Pressable>
        <DiamondCount value={profile.diamonds} onPress={onBuyDiamonds} />
      </View>
      <View style={s.center}>
        <Image source={LOGO} style={s.logo} resizeMode="contain" />
        <Title size={18} color={colors.muted}>
          Pilih kategori, lalu lawan 4 pemain. Kalau belum ada pemain lain, bot yang jadi lawanmu.
        </Title>
        <CategoryPicker value={category} onChange={onCategory} />
        <GameButton label="PLAY" big onPress={onPlay} loading={joining} style={s.play} />
        <GameButton label="Room Privat (main bareng teman)" color={colors.purple} onPress={onRoom} style={s.play} />
        {error ? <Text style={s.error}>{error}</Text> : null}
        <View style={s.row}>
          <GameButton label="Avatar Shop" color={colors.amber} onPress={onAvatarShop} style={s.flex} />
          <GameButton label="Top Up Diamond" color={colors.purple} onPress={onBuyDiamonds} style={s.flex} />
        </View>
      </View>
    </Screen>
  );
}

const s = StyleSheet.create({
  top: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", padding: 16 },
  me: { flexDirection: "row", alignItems: "center", gap: 10, flexShrink: 1 },
  name: { color: colors.white, fontWeight: "800", fontSize: 18, flexShrink: 1 },
  center: { flex: 1, alignItems: "center", justifyContent: "center", paddingHorizontal: 24, gap: 14 },
  logo: { width: 200, height: 160 },
  play: { width: 260 },
  row: { flexDirection: "row", gap: 12, width: 300 },
  flex: { flex: 1 },
  error: { color: colors.white, backgroundColor: "rgba(239,68,68,0.85)", padding: 10, borderRadius: 8, textAlign: "center" },
});
