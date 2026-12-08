import { Category } from "./gen/riddle/v1/game_pb";

export const CATEGORIES = [
  { id: Category.GENERAL, label: "Umum", icon: "🌏" },
  { id: Category.IT, label: "IT", icon: "💻" },
  { id: Category.FOOTBALL, label: "Sepakbola", icon: "⚽" },
] as const;

export function categoryLabel(c: Category) {
  const found = CATEGORIES.find((x) => x.id === c) ?? CATEGORIES[0];
  return `${found.icon} ${found.label}`;
}
