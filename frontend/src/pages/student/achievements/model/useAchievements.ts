import { useApiData } from "../../../../shared/lib/useApiData";
import { getEarnedBadges, getTotalXp } from "./achievements";

type AchievementsResponse = { earnedIds: string[] };

export function useAchievements(reloadKey = 0) {
  const { data, error, loading } = useApiData<AchievementsResponse>(
    "/api/me/achievements",
    reloadKey,
  );
  const earnedIds = new Set(data?.earnedIds ?? []);

  return {
    earnedIds,
    earnedBadges: getEarnedBadges(earnedIds),
    totalXp: getTotalXp(earnedIds),
    loading,
    error,
  };
}
