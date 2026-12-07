import { LinearGradient } from "expo-linear-gradient";
import type { ReactNode } from "react";
import {
  ActivityIndicator,
  Image,
  Pressable,
  StyleSheet,
  Text,
  View,
  type StyleProp,
  type ViewStyle,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { avatarSource } from "../avatars";
import { DIAMOND_ICON } from "../diamonds";
import { colors } from "../theme";

export const LOGO = require("../../assets/logo.png");

export function Screen({ children, style }: { children: ReactNode; style?: StyleProp<ViewStyle> }) {
  return (
    <LinearGradient colors={colors.gradient} style={styles.fill}>
      <SafeAreaView style={[styles.fill, style]}>{children}</SafeAreaView>
    </LinearGradient>
  );
}

type ButtonProps = {
  label: string;
  onPress: () => void;
  color?: string;
  disabled?: boolean;
  loading?: boolean;
  style?: StyleProp<ViewStyle>;
  big?: boolean;
};

export function GameButton({ label, onPress, color = colors.green, disabled, loading, style, big }: ButtonProps) {
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      disabled={disabled || loading}
      style={({ pressed }) => [
        styles.button,
        big && styles.buttonBig,
        { backgroundColor: color, opacity: disabled ? 0.5 : pressed ? 0.8 : 1 },
        style,
      ]}
    >
      {loading ? (
        <ActivityIndicator color={colors.white} />
      ) : (
        <Text style={[styles.buttonText, big && styles.buttonTextBig]}>{label}</Text>
      )}
    </Pressable>
  );
}

export function AvatarCircle({ id, size = 48, ring }: { id: number; size?: number; ring?: string }) {
  return (
    <View
      style={{
        width: size,
        height: size,
        borderRadius: size / 2,
        borderWidth: ring ? 3 : 1,
        borderColor: ring ?? "rgba(0,0,0,0.6)",
        backgroundColor: colors.amber,
        overflow: "hidden",
      }}
    >
      <Image source={avatarSource(id)} style={{ width: "100%", height: "100%" }} />
    </View>
  );
}

export function DiamondCount({ value, size = 22, onPress }: { value: number; size?: number; onPress?: () => void }) {
  const body = (
    <View style={styles.diamond}>
      <Image source={DIAMOND_ICON} style={{ width: size, height: size }} />
      <Text style={[styles.diamondText, { fontSize: size * 0.8 }]}>{value}</Text>
      {onPress ? <Text style={styles.plus}>+</Text> : null}
    </View>
  );
  return onPress ? (
    <Pressable accessibilityRole="button" accessibilityLabel="Beli diamond" onPress={onPress}>
      {body}
    </Pressable>
  ) : (
    body
  );
}

export function PlayerRow({
  name,
  avatarId,
  right,
  highlight,
  dim,
}: {
  name: string;
  avatarId: number;
  right?: ReactNode;
  highlight?: boolean;
  dim?: boolean;
}) {
  return (
    <View style={[styles.playerRow, highlight && styles.playerRowMe, dim && { opacity: 0.5 }]}>
      <AvatarCircle id={avatarId} size={40} />
      <Text style={styles.playerName} numberOfLines={1}>
        {name}
      </Text>
      {right}
    </View>
  );
}

export function Title({ children, size = 28, color = colors.white }: { children: ReactNode; size?: number; color?: string }) {
  return <Text style={[styles.title, { fontSize: size, color }]}>{children}</Text>;
}

export const styles = StyleSheet.create({
  fill: { flex: 1 },
  button: {
    paddingVertical: 12,
    paddingHorizontal: 20,
    borderRadius: 8,
    alignItems: "center",
    justifyContent: "center",
    minWidth: 110,
  },
  buttonBig: { paddingVertical: 16, borderRadius: 12 },
  buttonText: { color: colors.white, fontWeight: "700", fontSize: 16 },
  buttonTextBig: { fontSize: 22, fontWeight: "800" },
  diamond: {
    flexDirection: "row",
    alignItems: "center",
    gap: 6,
    backgroundColor: colors.card,
    paddingVertical: 6,
    paddingHorizontal: 12,
    borderRadius: 999,
  },
  diamondText: { color: colors.amberLight, fontWeight: "800" },
  plus: { color: colors.white, fontWeight: "800", fontSize: 18, marginLeft: 2 },
  playerRow: {
    flexDirection: "row",
    alignItems: "center",
    gap: 10,
    borderColor: colors.border,
    borderWidth: 2,
    borderRadius: 6,
    paddingVertical: 8,
    paddingHorizontal: 12,
    backgroundColor: colors.card,
    width: "100%",
  },
  playerRowMe: { borderColor: colors.amberLight },
  playerName: { color: colors.white, fontWeight: "700", fontSize: 17, flex: 1 },
  title: { fontWeight: "800", textAlign: "center" },
});
