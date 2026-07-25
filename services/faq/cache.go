package faq

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"

	"godb/github.com/db"
	"godb/github.com/models"
	"godb/github.com/redis"
)

const rootGroupKey = "root"

func childrenKey(groupKey string) string {
	return "faq:children:" + groupKey
}

func CacheFaqTree(ctx context.Context) error {

	rows, err := db.Db.QueryContext(ctx, `
		SELECT id, parent_id, message_ar, message_en, answer, display_order, vertical, is_active, created_at, updated_at
		FROM faq_nodes
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	groups := make(map[string][]models.FaqNode)

	for rows.Next() {
		var node models.FaqNode
		var parentId uuid.NullUUID
		var messageAr, messageEn, answer sql.NullString
		var updatedAt sql.NullTime

		if err := rows.Scan(
			&node.Id,
			&parentId,
			&messageAr,
			&messageEn,
			&answer,
			&node.DisplayOrder,
			&node.Vertical,
			&node.IsActive,
			&node.CreatedAt,
			&updatedAt,
		); err != nil {
			return err
		}

		if messageAr.Valid {
			node.MessageAr = &messageAr.String
		}
		if messageEn.Valid {
			node.MessageEn = &messageEn.String
		}
		if answer.Valid {
			node.Answer = &answer.String
		}
		if updatedAt.Valid {
			node.UpdatedAt = &updatedAt.Time
		}

		groupKey := rootGroupKey
		if parentId.Valid {
			node.ParentId = &parentId.UUID
			groupKey = parentId.UUID.String()
		}

		groups[groupKey] = append(groups[groupKey], node)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	existingKeys, err := redis.Rdb.Keys(ctx, childrenKey("*")).Result()
	if err != nil {
		return err
	}
	if len(existingKeys) > 0 {
		if err := redis.Rdb.Del(ctx, existingKeys...).Err(); err != nil {
			return err
		}
	}

	pipe := redis.Rdb.Pipeline()
	for groupKey, nodes := range groups {
		fields := make(map[string]interface{}, len(nodes))
		for _, n := range nodes {
			data, err := json.Marshal(n)
			if err != nil {
				return err
			}
			fields[n.Id.String()] = data
		}
		pipe.HSet(ctx, childrenKey(groupKey), fields)
	}

	_, err = pipe.Exec(ctx)
	return err
}
