import type { ImageSourcePropType } from "react-native";

export const DIAMOND_ICON: ImageSourcePropType = require("../assets/diamond.png");

export const DIAMOND_PACKS: { id: number; diamonds: number; price: number; image: ImageSourcePropType }[] = [
  { id: 1, diamonds: 200, price: 10000, image: require("../assets/diamon200.png") },
  { id: 2, diamonds: 500, price: 24000, image: require("../assets/diamond500.png") },
  { id: 3, diamonds: 1000, price: 45000, image: require("../assets/diamond1000.png") },
  { id: 4, diamonds: 1500, price: 60000, image: require("../assets/diamond1500.png") },
  { id: 5, diamonds: 2000, price: 85000, image: require("../assets/diamond2000.png") },
];

export function rupiah(n: number) {
  return "Rp " + n.toLocaleString("id-ID");
}
