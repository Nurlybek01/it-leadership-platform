import {
  AlarmClock,
  BookMarked,
  Clapperboard,
  Download,
  Gem,
  Library,
  Medal,
  User,
  Users,
  Atom,
  BookOpen,
  CircleCheck,
  Eraser,
  Flame,
  GitCommitHorizontal,
  GitPullRequest,
  GraduationCap,
  KeyRound,
  LifeBuoy,
  MessageSquare,
  Moon,
  PartyPopper,
  RefreshCcw,
  Rocket,
  ShieldCheck,
  Skull,
  Sparkles,
  Target,
  Trophy,
  UserCog,
  VenetianMask,
  Zap,
} from "lucide-react";
import type { ReactNode } from "react";
export type BadgeState = "earned" | "locked" | "secret";

// Каталог достижений на скелете AchievementBadge. Чтобы добавить новое,
// допишите объект в нужную группу. Условия получения — в description.
// Пока нет интеграции с GitHub, «получено» берётся из демо-набора earnedIds.
export type BadgeDef = {
  id: string;
  title: string;
  description: string;
  icon: ReactNode;
  xp: number;
  secret?: boolean;
  // Переопределяет цвета группы (нужно тировым: бронза / серебро / золото).
  colors?: { colorOuter: string; colorInner: string };
};

export type BadgeGroup = {
  id: string;
  title: string;
  hint: string;
  colorOuter: string;
  colorInner: string;
  badges: BadgeDef[];
};

// Демо: что считается полученным. Позже заменится ответом API.
const earnedIds = new Set([
  "first-sprint",
  "all-hands",
  "zero-warnings",
  "atomic",
  "contributor-bronze",
  "reviewer-bronze",
  "sprinter-bronze",
  "night-owl",
  "intro",
  "first-lecture",
  "collection",
]);

export const isEarned = (id: string) => earnedIds.has(id);

export function badgeState(badge: BadgeDef): BadgeState {
  if (isEarned(badge.id)) return "earned";
  return badge.secret ? "secret" : "locked";
}

const metal = {
  bronze: { colorOuter: "#E8A36B", colorInner: "#9C5A1E" },
  silver: { colorOuter: "#C9D2DC", colorInner: "#6B7A8C" },
  gold: { colorOuter: "#FFD54A", colorInner: "#B58A00" },
};

export const badgeGroups: BadgeGroup[] = [
  {
    id: "team",
    title: "Командная работа и лидерство",
    hint: "Как вы работаете в команде и ведёте её за собой.",
    colorOuter: "#7CD11E",
    colorInner: "#4A9300",
    badges: [
      { id: "first-sprint", title: "Первый спринт", description: "Команда создала рабочую ветку по практике и сделала первый коммит.", icon: <Rocket />, xp: 100 },
      { id: "all-hands", title: "Синхронизация", description: "В ветке практики есть коммиты от всех участников команды без исключения.", icon: <RefreshCcw />, xp: 150 },
      { id: "gatekeeper", title: "Привратник качества", description: "Проверили и заапрувили минимум 3 Pull Request'а сокомандников.", icon: <ShieldCheck />, xp: 150 },
      { id: "knowledge-keeper", title: "Хранитель знаний", description: "README.md или документация практики заполнены по шаблону и прошли проверку.", icon: <BookOpen />, xp: 120 },
      { id: "lifeline", title: "Спасательный круг", description: "Закоммитили правки в чужую часть задачи и помогли довести PR команды до слияния.", icon: <LifeBuoy />, xp: 150 },
      { id: "role-master", title: "Ролевой мастер", description: "3 практики подряд выполнены на 90%+ в рамках закреплённой за вами роли.", icon: <UserCog />, xp: 250 },
    ],
  },
  {
    id: "engineering",
    title: "Инженерная культура и Git-гигиена",
    hint: "Аккуратный код, понятная история и безопасные привычки.",
    colorOuter: "#5B9DFF",
    colorInner: "#1F5FC9",
    badges: [
      { id: "zero-warnings", title: "Чистый лист", description: "Практика сдана с 0 замечаний от линтеров и статических анализаторов.", icon: <Sparkles />, xp: 120 },
      { id: "atomic", title: "Атомарность", description: "Серия из 5+ осмысленных коммитов вместо одного огромного «свального».", icon: <Atom />, xp: 100 },
      { id: "review-master", title: "Мастер ревью", description: "Оставили минимум 5 содержательных комментариев к коду или артефактам в PR.", icon: <MessageSquare />, xp: 120 },
      { id: "green-build", title: "Зелёный билд", description: "Автотесты и проверки CI прошли успешно с первого пуша PR.", icon: <CircleCheck />, xp: 120 },
      { id: "no-leaks", title: "Без утечек", description: "За весь семестр ни разу не закоммичены .env, ключи, токены и лишние тяжёлые файлы.", icon: <KeyRound />, xp: 300 },
    ],
  },
  {
    id: "progress",
    title: "Учебный прогресс и дисциплина",
    hint: "Сроки, теория и результат.",
    colorOuter: "#FFB84D",
    colorInner: "#C27400",
    badges: [
      { id: "no-panic", title: "Без паники", description: "Финальный PR на проверку открыт больше чем за 24 часа до дедлайна.", icon: <AlarmClock />, xp: 100 },
      { id: "in-flow", title: "В потоке", description: "3 практики подряд сданы вовремя и без отправки на доработку.", icon: <Flame />, xp: 200 },
      { id: "theory-practice", title: "Теоретик-практик", description: "Изучены 100% лекций по теме модуля до начала практического задания.", icon: <GraduationCap />, xp: 100 },
      { id: "high-bar", title: "Высокая планка", description: "95–100% соответствия заданию по автопроверке и подтверждение преподавателя.", icon: <Target />, xp: 200 },
      { id: "numero-uno", title: "Первопроходец", description: "Ваша команда первой в потоке закрыла практику на максимальный балл.", icon: <Trophy />, xp: 300 },
    ],
  },
  {
    id: "platform",
    title: "Обучение и платформа",
    hint: "Профиль, лекции и работа с материалами курса.",
    colorOuter: "#FF7A9A",
    colorInner: "#C2305A",
    badges: [
      { id: "intro", title: "Знакомство", description: "Заполнили профиль: ФИО, ник, группу, направление в IT и описание о себе.", icon: <User />, xp: 50 },
      { id: "first-lecture", title: "Первая лекция", description: "Открыли и изучили первую лекцию в разделе «Модули».", icon: <BookMarked />, xp: 50 },
      { id: "cinema", title: "Киноман", description: "Досмотрели до конца первое видео лекции.", icon: <Clapperboard />, xp: 75 },
      { id: "all-lectures", title: "Читальный зал", description: "Изучили все опубликованные лекции модуля.", icon: <Library />, xp: 200 },
      { id: "collector", title: "Коллекционер", description: "Скачали 5 материалов к лекциям: презентации, конспекты и документы.", icon: <Download />, xp: 75 },
      { id: "team-builder", title: "Собрать команду", description: "Создали группу минимум с тремя участниками на вкладке «Команда».", icon: <Users />, xp: 100 },
      { id: "collection", title: "Полная витрина", description: "Получили 10 любых достижений.", icon: <Gem />, xp: 250 },
      { id: "master", title: "Мастер платформы", description: "Достигли 5 уровня.", icon: <Medal />, xp: 500 },
    ],
  },
  {
    id: "contributor",
    title: "Контрибьютор",
    hint: "Коммиты в командные ветки: 10 / 30 / 100.",
    ...metal.bronze,
    badges: [
      { id: "contributor-bronze", colors: metal.bronze, title: "Контрибьютор · Бронза", description: "10 коммитов в командные ветки.", icon: <GitCommitHorizontal />, xp: 50 },
      { id: "contributor-silver", colors: metal.silver, title: "Контрибьютор · Серебро", description: "30 коммитов в командные ветки.", icon: <GitCommitHorizontal />, xp: 150 },
      { id: "contributor-gold", colors: metal.gold, title: "Контрибьютор · Золото", description: "100 коммитов в командные ветки.", icon: <GitCommitHorizontal />, xp: 400 },
    ],
  },
  {
    id: "reviewer",
    title: "Ревьюер",
    hint: "Проверенные Pull Request'ы: 3 / 10 / 25.",
    ...metal.bronze,
    badges: [
      { id: "reviewer-bronze", colors: metal.bronze, title: "Ревьюер · Бронза", description: "3 проверенных Pull Request'а.", icon: <GitPullRequest />, xp: 50 },
      { id: "reviewer-silver", colors: metal.silver, title: "Ревьюер · Серебро", description: "10 проверенных Pull Request'ов.", icon: <GitPullRequest />, xp: 150 },
      { id: "reviewer-gold", colors: metal.gold, title: "Ревьюер · Золото", description: "25 проверенных Pull Request'ов.", icon: <GitPullRequest />, xp: 400 },
    ],
  },
  {
    id: "sprinter",
    title: "Спринтер",
    hint: "Закрытые практики: 1 / 4 / 8.",
    ...metal.bronze,
    badges: [
      { id: "sprinter-bronze", colors: metal.bronze, title: "Спринтер · Бронза", description: "Закрыта 1 практика.", icon: <Zap />, xp: 100 },
      { id: "sprinter-silver", colors: metal.silver, title: "Спринтер · Серебро", description: "Закрыты 4 практики.", icon: <Zap />, xp: 250 },
      { id: "sprinter-gold", colors: metal.gold, title: "Спринтер · Золото", description: "Закрыты 8 практик.", icon: <Zap />, xp: 500 },
    ],
  },
  {
    id: "secret",
    title: "Секретные",
    hint: "Условия скрыты, пока достижение не получено.",
    colorOuter: "#B98CFF",
    colorInner: "#6D32C9",
    badges: [
      { id: "night-owl", title: "Ночной деплой", description: "Коммит или открытие PR между 02:00 и 05:00 утра.", icon: <Moon />, xp: 25, secret: true },
      { id: "necromancer", title: "Некромант", description: "Успешно смержена ветка, в которую не было пушей больше 7 дней.", icon: <Skull />, xp: 200, secret: true },
      { id: "refactor", title: "Рефактор", description: "В одном коммите удалено больше строк, чем добавлено, при этом тесты на месте и все проверки проходят.", icon: <Eraser />, xp: 150, secret: true },
      { id: "friday-evening", title: "Вечер пятницы", description: "Пуш изменений в пятницу после 18:00 без поломки проверок и билда.", icon: <PartyPopper />, xp: 25, secret: true },
      { id: "dark-horse", title: "Тёмная лошадка", description: "Преподаватель отметил ваш ключевой вклад: PR закрыт перед дедлайном в непростой для команды практике.", icon: <VenetianMask />, xp: 200, secret: true },
    ],
  },
];
