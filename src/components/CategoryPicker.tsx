import { Pressable, StyleSheet, Text, View } from "react-native";
import { CATEGORIES } from "../categories";
import type { Category } from "../gen/riddle/v1/game_pb";
import { colors } from "../theme";

type Props = { value: Category; onChange: (c: Category) => void };

export default function CategoryPicker({ value, onChange }: Props) {
  return (
    <View style={s.row} accessibilityRole="radiogroup">
      {CATEGORIES.map((c) => {
        const on = c.id === value;
        return (
          <Pressable
            key={c.id}
            accessibilityRole="radio"
            accessibilityState={{ selected: on }}
            accessibilityLabel={`Kategori ${c.label}`}
            onPress={() => onChange(c.id)}
            style={[s.chip, on && s.chipOn]}
          >
            <Text style={s.icon}>{c.icon}</Text>
            <Text style={[s.label, on && s.labelOn]}>{c.label}</Text>
          </Pressable>
        );
      })}
    </View>
  );
}

const s = StyleSheet.create({
  row: { flexDirection: "row", gap: 8, width: 300 },
  chip: {
    flex: 1,
    alignItems: "center",
    paddingVertical: 8,
    borderRadius: 12,
    borderWidth: 2,
    borderColor: "rgba(255,255,255,0.4)",
    backgroundColor: colors.card,
  },
  chipOn: { borderColor: colors.amberLight, backgroundColor: "rgba(251,191,36,0.25)" },
  icon: { fontSize: 22 },
  label: { color: colors.muted, fontWeight: "700", marginTop: 2 },
  labelOn: { color: colors.white },
});
