import type { ImageSourcePropType } from "react-native";

// Ids must stay 0..11: the server picks bot avatars from the same range
// (server/internal/game/questions.go AvatarCount).
export const AVATARS: ImageSourcePropType[] = [
  require("../assets/AVATAR/Ellipse 1.png"),
  require("../assets/AVATAR/Ellipse 2.png"),
  require("../assets/AVATAR/Ellipse 3.png"),
  require("../assets/AVATAR/Ellipse 4.png"),
  require("../assets/AVATAR/Ellipse 5.png"),
  require("../assets/AVATAR/Ellipse 6.png"),
  require("../assets/AVATAR/Ellipse 7.png"),
  require("../assets/AVATAR/Ellipse 8.png"),
  require("../assets/AVATAR/Ellipse 9.png"),
  require("../assets/AVATAR/Ellipse 10.png"),
  require("../assets/AVATAR/Ellipse 12.png"),
  require("../assets/AVATAR/Ellipse 13.png"),
];

export const FREE_AVATARS = [0, 1, 2, 3, 4, 5];

// Premium avatars sold in the avatar shop, price in diamonds.
export const PREMIUM_AVATARS: { id: number; price: number }[] = [
  { id: 6, price: 150 },
  { id: 7, price: 180 },
  { id: 8, price: 200 },
  { id: 9, price: 200 },
  { id: 10, price: 250 },
  { id: 11, price: 300 },
];

export function avatarSource(id: number): ImageSourcePropType {
  return AVATARS[id] ?? AVATARS[0];
}
