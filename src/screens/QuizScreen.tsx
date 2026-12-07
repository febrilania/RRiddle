import { AntDesign, MaterialCommunityIcons } from "@expo/vector-icons";
import { Pressable, ScrollView, StyleSheet, Text, View } from "react-native";
import { AvatarCircle, Screen, Title } from "../components/ui";
import { Phase, type Match } from "../gen/riddle/v1/game_pb";
import { colors } from "../theme";
import { useCountdown } from "../useCountdown";

type Props = {
  match: Match;
  me: string;
  pendingChoice: number | null;
  onAnswer: (choice: number) => void;
  onQuit: () => void;
};

const LETTERS = ["A", "B", "C", "D", "E", "F"];

export default function QuizScreen({ match, me, pendingChoice, onAnswer, onQuit }: Props) {
  const ms = useCountdown(match.remainingMs, `${match.phase}-${match.questionIndex}`);
  const fraction = match.phaseDurationMs > 0 ? ms / match.phaseDurationMs : 0;
  const reveal = match.phase === Phase.REVEAL;
  const myChoice = match.myChoice >= 0 ? match.myChoice : pendingChoice;
  const players = [...match.players].sort((a, b) => b.score - a.score);

  if (match.phase === Phase.STARTING) {
    return (
      <Screen style={s.center}>
        <Title size={26}>Lawanmu sudah siap!</Title>
        <View style={s.vs}>
          {match.players.map((p) => (
            <View key={p.id} style={s.vsItem}>
              <AvatarCircle id={p.avatarId} size={54} ring={p.id === me ? colors.amberLight : colors.white} />
              <Text style={s.vsName} numberOfLines={1}>
                {p.name}
              </Text>
            </View>
          ))}
        </View>
        <Text style={s.bigCount}>{Math.max(1, Math.ceil(ms / 1000))}</Text>
      </Screen>
    );
  }

  const q = match.question;
  return (
    <Screen>
      <View style={s.top}>
        <Text style={s.counter}>
          Soal {match.questionIndex + 1}/{match.totalQuestions}
        </Text>
        <Text style={s.seconds}>{reveal ? "" : `${Math.ceil(ms / 1000)} s`}</Text>
        <Pressable accessibilityRole="button" accessibilityLabel="Keluar dari pertandingan" onPress={onQuit} hitSlop={12}>
          <AntDesign name="close-circle" size={26} color={colors.white} />
        </Pressable>
      </View>
      <View style={s.barTrack}>
        <View
          style={[
            s.bar,
            { width: `${Math.round((reveal ? 0 : fraction) * 100)}%`, backgroundColor: fraction < 0.3 ? colors.red : colors.amberLight },
          ]}
        />
      </View>

      <ScrollView contentContainerStyle={s.body}>
        <View style={s.scores}>
          {players.map((p) => (
            <View key={p.id} style={[s.scoreItem, p.left && { opacity: 0.4 }]}>
              <View>
                <AvatarCircle id={p.avatarId} size={40} ring={p.id === me ? colors.amberLight : undefined} />
                {p.answered && !reveal ? (
                  <View style={s.check}>
                    <MaterialCommunityIcons name="check-bold" size={12} color={colors.white} />
                  </View>
                ) : null}
              </View>
              <Text style={s.scoreName} numberOfLines={1}>
                {p.id === me ? "Kamu" : p.name}
              </Text>
              <Text style={s.scoreValue}>{p.score}</Text>
            </View>
          ))}
        </View>

        {q ? (
          <>
            <Text style={s.category}>{q.category}</Text>
            <View style={s.questionBox}>
              <Text style={s.question}>{q.text}</Text>
            </View>
            <View style={s.choices}>
              {q.choices.map((c, i) => {
                const picked = myChoice === i;
                const correct = reveal && match.correctIndex === i;
                const wrong = reveal && picked && !correct;
                return (
                  <Pressable
                    key={i}
                    accessibilityRole="button"
                    disabled={reveal || myChoice != null}
                    onPress={() => onAnswer(i)}
                    style={({ pressed }) => [
                      s.choice,
                      picked && !reveal && s.choicePicked,
                      correct && s.choiceCorrect,
                      wrong && s.choiceWrong,
                      reveal && !correct && !wrong && { opacity: 0.6 },
                      pressed && { opacity: 0.8 },
                    ]}
                  >
                    <Text style={[s.letter, (correct || wrong || picked) && { color: colors.white }]}>{LETTERS[i]}</Text>
                    <Text style={[s.choiceText, (correct || wrong || picked) && { color: colors.white }]}>{c}</Text>
                  </Pressable>
                );
              })}
            </View>
            <Text style={s.feedback}>
              {reveal
                ? myChoice == null
                  ? "Waktu habis!"
                  : match.myPoints > 0
                    ? `Benar! +${match.myPoints}`
                    : "Salah, tetap semangat!"
                : myChoice != null
                  ? "Jawaban terkunci, menunggu pemain lain…"
                  : ""}
            </Text>
          </>
        ) : null}
      </ScrollView>
    </Screen>
  );
}

const s = StyleSheet.create({
  center: { alignItems: "center", justifyContent: "center", gap: 20, padding: 16 },
  vs: { flexDirection: "row", flexWrap: "wrap", justifyContent: "center", gap: 14 },
  vsItem: { alignItems: "center", width: 70, gap: 4 },
  vsName: { color: colors.white, fontWeight: "700", fontSize: 13 },
  bigCount: { fontSize: 96, fontWeight: "900", color: colors.amberLight },
  top: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", paddingHorizontal: 16, paddingTop: 12 },
  counter: { color: colors.white, fontWeight: "800", fontSize: 18 },
  seconds: { color: colors.amberLight, fontWeight: "900", fontSize: 22 },
  barTrack: { height: 8, backgroundColor: colors.card, borderRadius: 4, marginHorizontal: 16, marginTop: 10, overflow: "hidden" },
  bar: { height: "100%", borderRadius: 4 },
  body: { padding: 16, gap: 14, alignItems: "center" },
  scores: { flexDirection: "row", justifyContent: "center", gap: 8, flexWrap: "wrap" },
  scoreItem: { alignItems: "center", width: 62, gap: 2 },
  scoreName: { color: colors.white, fontSize: 11, fontWeight: "600", maxWidth: 62 },
  scoreValue: { color: colors.amberLight, fontWeight: "800", fontSize: 13 },
  check: { position: "absolute", right: -4, bottom: -2, backgroundColor: colors.green, borderRadius: 8, padding: 2 },
  category: { color: colors.white, backgroundColor: colors.card, paddingHorizontal: 12, paddingVertical: 4, borderRadius: 999, fontWeight: "700", overflow: "hidden" },
  questionBox: { backgroundColor: colors.white, borderRadius: 12, padding: 18, width: "100%", maxWidth: 480, minHeight: 100, justifyContent: "center" },
  question: { color: colors.ink, fontSize: 20, fontWeight: "800", textAlign: "center" },
  choices: { width: "100%", maxWidth: 480, gap: 10 },
  choice: {
    flexDirection: "row",
    alignItems: "center",
    gap: 12,
    backgroundColor: "rgba(255,255,255,0.92)",
    borderRadius: 10,
    paddingVertical: 14,
    paddingHorizontal: 14,
    borderWidth: 2,
    borderColor: "transparent",
  },
  choicePicked: { backgroundColor: colors.purple, borderColor: colors.white },
  choiceCorrect: { backgroundColor: colors.green, borderColor: colors.white },
  choiceWrong: { backgroundColor: colors.red, borderColor: colors.white },
  letter: { fontWeight: "900", color: colors.purple, fontSize: 18, width: 20 },
  choiceText: { color: colors.ink, fontSize: 17, fontWeight: "700", flex: 1 },
  feedback: { color: colors.white, fontWeight: "800", fontSize: 18, minHeight: 26, textAlign: "center" },
});
