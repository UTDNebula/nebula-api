package graph

import (
	"context"
	"time"

	"github.com/UTDNebula/nebula-api/graphql/graph/model"
	"github.com/UTDNebula/nebula-api/graphql/loaders"
	"github.com/UTDNebula/nebula-api/shared/configs"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Sections is the resolver for the sections field.
func (r *queryResolver) Sections(ctx context.Context, filter *model.SectionFilter, offset int32) ([]*model.Section, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var sections []*model.Section

	// building mongo query from filter (nil filter --> empty query --> return all)
	sectionQuery := bson.M{}
	if filter != nil {
		bsonBytes, err := bson.Marshal(filter)
		if err != nil {
			return nil, err
		}
		if err := bson.Unmarshal(bsonBytes, &sectionQuery); err != nil {
			return nil, err
		}
	}

	// pagination logic
	paginate := options.Find().SetSkip(int64(offset)).SetLimit(configs.GetEnvLimit())

	// query database
	cursor, err := r.SectionCollection.Find(timeoutCtx, sectionQuery, paginate)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cursor.Close(timeoutCtx) }()

	// Decode
	if err := cursor.All(timeoutCtx, &sections); err != nil {
		return nil, err
	}

	return sections, nil
}

// Section is the resolver for the section field by ID.
func (r *queryResolver) Section(ctx context.Context, id bson.ObjectID) (*model.Section, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// decoding to a real value and not a nullptr
	var section model.Section
	var err error

	result := r.SectionCollection.FindOne(timeoutCtx, bson.M{"_id": id})
	if err = result.Decode(&section); err != nil {
		return nil, err
	}

	return &section, nil
}

func (r *sectionResolver) CourseReference(ctx context.Context, obj *model.Section) (*model.Course, error) {
	return r.Query().Course(ctx, obj.CourseReference)
}

func (r *sectionResolver) Professors(ctx context.Context, obj *model.Section) ([]*model.Professor, error) {
	return loaders.GetProfessors(ctx, obj.Professors)
}
