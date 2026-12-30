package graph

import (
	"context"
	"errors"
	"time"

	"github.com/UTDNebula/nebula-api/graphql/graph/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Budget is the resolver for the budget field.
func (r *queryResolver) Budget(ctx context.Context, year string) (*model.Budget, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var budget model.Budget
	err := r.BudgetCollection.FindOne(timeoutCtx, bson.M{"_id": year}).Decode(&budget)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return &model.Budget{
				ID:                    year,
				OperatingBudget:       nil,
				AnnualFinancialReport: nil,
			}, nil
		}
		return nil, err
	}
	return &budget, nil
}
