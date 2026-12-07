import { MaterialCommunityIcons } from "@expo/vector-icons";
import { useState } from "react";
import { Image, KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, Text, TextInput, View } from "react-native";
import { AVATARS } from "../avatars";
import { AvatarCircle, GameButton, LOGO, Screen, Title } from "../components/ui";
import type { LocalProfile } from "../storage";
import { colors } from "../theme";

type Props = {
  profile: LocalProfile;
  onSave: (name: string, avatarId: number) => void;
  onCancel?: () => void;
  onOpenShop?: () => void;
};

export default function ProfileScreen({ profile, onSave, onCancel, onOpenShop }: Props) {
  const [name, setName] = useState(profile.name);
  const [avatarId, setAvatarId] = useState(profile.avatarId);
  const valid = name.trim().length >= 2;

  return (
    <Screen>
      <KeyboardAvoidingView behavior={Platform.OS === "ios" ? "padding" : undefined} style={{ flex: 1 }}>
        <ScrollView contentContainerStyle={s.content} keyboardShouldPersistTaps="handled">
          <Image source={LOGO} style={s.logo} resizeMode="contain" />
          <Title>Choose Your Avatar</Title>
          <View style={s.grid}>
            {AVATARS.map((_, id) => {
              const owned = profile.ownedAvatars.includes(id);
              return (
                <Pressable
                  key={id}
                  accessibilityRole="button"
                  accessibilityLabel={owned ? `Avatar ${id + 1}` : `Avatar ${id + 1} terkunci`}
                  onPress={() => (owned ? setAvatarId(id) : onOpenShop?.())}
                  style={{ opacity: owned ? 1 : 0.45 }}
                >
                  <AvatarCircle id={id} size={60} ring={avatarId === id ? colors.amberLight : undefined} />
                  {!owned && (
                    <View style={s.lock}>
                      <MaterialCommunityIcons name="lock" size={18} color={colors.white} />
                    </View>
                  )}
                </Pressable>
              );
            })}
          </View>
          {onOpenShop ? <Text style={s.hint}>Avatar terkunci bisa dibeli di Avatar Shop.</Text> : null}
          <View style={s.form}>
            <View style={s.inputRow}>
              <MaterialCommunityIcons name="pencil-box-outline" size={32} color="gray" />
              <TextInput
                value={name}
                onChangeText={setName}
                placeholder="Your Name"
                placeholderTextColor="#9ca3af"
                maxLength={16}
                style={s.input}
                autoCapitalize="words"
                returnKeyType="done"
                onSubmitEditing={() => valid && onSave(name.trim(), avatarId)}
              />
            </View>
            <GameButton label="Continue" big disabled={!valid} onPress={() => onSave(name.trim(), avatarId)} />
            {onCancel ? <GameButton label="Batal" color={colors.red} onPress={onCancel} /> : null}
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    </Screen>
  );
}

const s = StyleSheet.create({
  content: { alignItems: "center", paddingVertical: 32, paddingHorizontal: 16, gap: 16 },
  logo: { width: 160, height: 130 },
  grid: { flexDirection: "row", flexWrap: "wrap", justifyContent: "center", gap: 18, maxWidth: 340 },
  lock: { position: "absolute", right: -2, bottom: -2, backgroundColor: colors.ink, borderRadius: 12, padding: 3 },
  hint: { color: colors.muted, fontSize: 13 },
  form: { width: 280, gap: 12, marginTop: 8 },
  inputRow: {
    flexDirection: "row",
    alignItems: "center",
    backgroundColor: colors.white,
    borderRadius: 8,
    paddingHorizontal: 6,
  },
  input: { flex: 1, fontSize: 18, paddingVertical: 10, paddingHorizontal: 6, color: colors.ink },
});
