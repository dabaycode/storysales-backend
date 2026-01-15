package clickdb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/sirupsen/logrus"
	"gitlab.com/softeamapps/storysdk-backend/internal/api/model"
)

type ReactionsStatisticRepo struct {
	db driver.Conn
}

func NewReactionsStatistic(cdb *driver.Conn) *ReactionsStatisticRepo {
	return &ReactionsStatisticRepo{
		db: *cdb,
	}
}

type ReactionStatistic struct {
	AppID    string
	GroupID  string
	StoryID  string
	WidgetID string
	UserID   string
	Type     string
	Value    string
	Locale   string
}

func (r *ReactionsStatisticRepo) SelectCount(ctx context.Context, query string) (uint64, error) {
	var count uint64
	if err := r.db.QueryRow(ctx, query).Scan(&count); err != nil {
		logrus.Errorln(err)
		return 0, nil
	}

	return count, nil
}

func (r *ReactionsStatisticRepo) SelectStatisticCount(ctx context.Context, query string) ([]model.StatisticCountStruct, error) {
	var result []model.StatisticCountStruct
	if err := r.db.Select(ctx, &result, query); err != nil {
		logrus.Errorln(err)
		return nil, err
	}

	return result, nil
}

func (r *ReactionsStatisticRepo) Select(ctx context.Context, query string) ([]model.ReactionCh, error) {
	var result []model.ReactionCh
	if err := r.db.Select(ctx, &result, query); err != nil {
		logrus.Errorln(err)
		return nil, err
	}

	return result, nil
}

func (r *ReactionsStatisticRepo) ActiveUsersByApp(ctx context.Context, appID string, startDate, endDate time.Time, period model.AnalyticsPeriod) ([]model.AnalyticsUsersUnit, error) {
	periodFunction := getPeriodFunction(period)

	query := fmt.Sprintf(`
		SELECT %s(created_at) AS date, 
		       count(DISTINCT user_id) AS total 
		FROM story_reactions 
		WHERE created_at >= ? 
		  AND created_at <= ? 
		  AND app_id = ?
		GROUP BY date 
		ORDER BY date ASC
	`, periodFunction)

	var result []model.AnalyticsUsersUnit
	if err := r.db.Select(ctx, &result, query, startDate, endDate, appID); err != nil {
		logrus.Errorln(err)
		return nil, err
	}
	return result, nil
}

func (r *ReactionsStatisticRepo) ActiveUsersByOwner(ctx context.Context, userID string, startDate, endDate time.Time, period model.AnalyticsPeriod) ([]model.AnalyticsUsersUnit, error) {
	periodFunction := getPeriodFunction(period)

	query := fmt.Sprintf(`
		SELECT %s(created_at) AS date, 
		       count(DISTINCT user_id) AS total 
		FROM story_reactions 
		WHERE created_at >= ? 
		  AND created_at <= ? 
		  AND owner_id = ?
		GROUP BY date 
		ORDER BY date ASC
	`, periodFunction)

	var result []model.AnalyticsUsersUnit
	if err := r.db.Select(ctx, &result, query, startDate, endDate, userID); err != nil {
		logrus.Errorln(err)
		return nil, err
	}
	return result, nil
}

func (r *ReactionsStatisticRepo) ReportByApp(ctx context.Context, appID string, startDate, endDate time.Time, unit model.AnalyticsReportUnit) ([]model.AnalyticsReportItem, error) {
	query := fmt.Sprintf(`
		SELECT %s as value, 
		       count(DISTINCT user_id) AS total 
		FROM story_reactions 
		WHERE created_at >= ? 
		  AND created_at <= ? 
		  AND app_id = ?
		GROUP BY value 
		ORDER BY value ASC
	`, unit)

	var result []model.AnalyticsReportItem
	if err := r.db.Select(ctx, &result, query, startDate, endDate, appID); err != nil {
		logrus.Errorln(err)
		return nil, err
	}
	return result, nil
}

func (r *ReactionsStatisticRepo) ReportByOwner(ctx context.Context, ownerID string, startDate, endDate time.Time, unit model.AnalyticsReportUnit) ([]model.AnalyticsReportItem, error) {
	query := fmt.Sprintf(`
		SELECT %s as value, 
		       count(DISTINCT user_id) AS total 
		FROM story_reactions 
		WHERE created_at >= ? 
		  AND created_at <= ? 
		  AND owner_id = ?
		GROUP BY value 
		ORDER BY value ASC
	`, unit)

	var result []model.AnalyticsReportItem
	if err := r.db.Select(ctx, &result, query, startDate, endDate, ownerID); err != nil {
		logrus.Errorln(err)
		return nil, err
	}
	return result, nil
}

func (r *ReactionsStatisticRepo) MonthlyActiveUsersReport(ctx context.Context, startDate, endDate time.Time) ([]model.AnalyticsReportItem, error) {
	query := `
		SELECT owner_id AS value, 
		count(DISTINCT user_id) AS total 
		FROM story_reactions
		WHERE created_at >= toStartOfMonth(now()) 
		AND created_at <= now()
		AND owner_id IN (
			SELECT DISTINCT owner_id
			FROM story_reactions
			WHERE created_at >= ?
				AND created_at <= ? 
		)
		GROUP BY owner_id
		ORDER BY owner_id ASC`

	var result []model.AnalyticsReportItem
	if err := r.db.Select(ctx, &result, query, startDate, endDate); err != nil {
		logrus.Errorln(err)
		return nil, err
	}
	return result, nil
}

func (r *ReactionsStatisticRepo) MonthlyActiveUsers(ctx context.Context, userID string, startDate, endDate time.Time) (uint64, error) {
	query := `
		SELECT count(DISTINCT user_id) AS total 
		FROM story_reactions
		WHERE created_at >= ?
			AND created_at <= ? 
			AND owner_id = ?`

	var result uint64
	if err := r.db.QueryRow(ctx, query, startDate, endDate, userID).Scan(&result); err != nil {
		logrus.Errorln(err)
		return 0, err
	}
	return result, nil
}

func (r *ReactionsStatisticRepo) ButchInsert(ctx context.Context, dataReactions []model.Reaction) error {
	batch, err := r.db.PrepareBatch(ctx, "INSERT INTO story_reactions (reaction_id, owner_id, app_id, group_id, story_id, widget_id, user_id, reaction_type, reaction_value, locale, country, device, os, created_at)")
	if err != nil {
		logrus.Errorln(err)
		return err
	}

	for _, data := range dataReactions {
		err = batch.Append(
			data.ID.Hex(),
			data.OwnerID.Hex(),
			data.AppID.Hex(),
			data.GroupID.Hex(),
			data.StoryID.Hex(),
			data.WidgetID,
			data.UserID,
			string(data.Type),
			fmt.Sprintf("%v", data.Value),
			data.Locale,
			data.Country,
			strings.ToLower(data.Device),
			strings.ToLower(data.OS),
			data.CreatedAt,
		)
		if err != nil {
			logrus.Errorln(err)
			return err
		}
	}
	return batch.Send()
}

func getPeriodFunction(period model.AnalyticsPeriod) string {
	switch period {
	case model.AnalyticsPeriodDay:
		return "toStartOfDay"
	case model.AnalyticsPeriodWeek:
		return "toStartOfWeek"
	case model.AnalyticsPeriodMonth:
		return "toStartOfMonth"
	default:
		return "toStartOfDay"
	}
}

func (r *ReactionsStatisticRepo) GroupsStatistic(ctx context.Context, groupIDs []string, startDate, endDate string) ([]model.AnalyticsGroup, error) {
	query, err := makeGroupsStatisticQuery(groupIDs, startDate, endDate)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	var result []model.AnalyticsGroup
	if err := r.db.Select(ctx, &result, query); err != nil {
		logrus.Errorln(err)
		return nil, err
	}
	return result, nil
}

func (r *ReactionsStatisticRepo) StoriesStatistic(ctx context.Context, storyIDs []string, startDate, endDate string) ([]model.AnalyticsStory, error) {
	query, err := makeStoriesStatisticQuery(storyIDs, startDate, endDate)
	if err != nil {
		logrus.Error(err)
		return nil, err
	}
	logrus.Info(query)
	var result []model.AnalyticsStory
	if err := r.db.Select(ctx, &result, query); err != nil {
		logrus.Errorln(err)
		return nil, err
	}
	return result, nil
}

func (r *ReactionsStatisticRepo) WidgetsByStory(ctx context.Context, storyID string, startDate, endDate time.Time) ([]model.AnalyticsWidget, error) {
	if storyID == "" {
		err := fmt.Errorf("empty storyID")
		logrus.Error(err)
		return nil, err
	}

	query := `
		SELECT
			widget_id,
			reaction_value,
			reaction_type,
			count(reaction_value) as total
		FROM story_reactions
		WHERE
			created_at >= ?
			AND created_at <= ?
			AND story_id = ?
			AND widget_id != ''
		GROUP BY widget_id, reaction_type, reaction_value`

	var stat []model.AnalyticsWidget
	if err := r.db.Select(ctx, &stat, query, startDate, endDate, storyID); err != nil {
		logrus.Errorln(err)
		return nil, err
	}
	return stat, nil
}

func makeGroupsStatisticQuery(groupIDs []string, startDate, endDate string) (string, error) {
	if len(groupIDs) == 0 {
		return "", fmt.Errorf("empty groupIDs")
	}
	query := fmt.Sprintf(`SELECT
			group_id,
			SUM(open) AS open,
			SUM(click) AS click,
			SUM(impression) AS impression,
			SUM(duration) AS duration
		FROM story_groups_summary
		WHERE group_id IN ('%s')`,
		strings.Join(groupIDs, "','"),
	)

	if startDate != "" {
		from, err := time.Parse(time.RFC3339, startDate)
		if err != nil {
			return "", err
		}
		query += fmt.Sprintf(` AND day >= '%s'`, from.Format("2006-01-02"))
	}
	if endDate != "" {
		to, err := time.Parse(time.RFC3339, endDate)
		if err != nil {
			return "", err
		}
		query += fmt.Sprintf(` AND day <= '%s'`, to.Format("2006-01-02"))
	}

	query += ` GROUP BY group_id`
	query = strings.ReplaceAll(query, "\n", " ")
	query = strings.ReplaceAll(query, "\t", "")
	return query, nil
}

func makeStoriesStatisticQuery(storyIDs []string, startDate, endDate string) (string, error) {
	if len(storyIDs) == 0 {
		return "", fmt.Errorf("empty storyIDs")
	}
	query := fmt.Sprintf(`
	SELECT
		story_id,
		SUM(action) AS action,
		SUM(open) AS open,
		SUM(close) AS close,
		SUM(next) AS next,
		SUM(back) AS back,
		SUM(duration) AS duration
	FROM story_stories_summary
	WHERE story_id IN ('%s')`,
		strings.Join(storyIDs, "','"),
	)

	if startDate != "" {
		from, err := time.Parse(time.RFC3339, startDate)
		if err != nil {
			return "", err
		}
		query += fmt.Sprintf(` AND day >= '%s'`, from.Format("2006-01-02"))
	}
	if endDate != "" {
		to, err := time.Parse(time.RFC3339, endDate)
		if err != nil {
			return "", err
		}
		query += fmt.Sprintf(` AND day <= '%s'`, to.Format("2006-01-02"))
	}

	query += ` GROUP BY story_id`
	query = strings.ReplaceAll(query, "\n", " ")
	query = strings.ReplaceAll(query, "\t", "")
	return query, nil
}
