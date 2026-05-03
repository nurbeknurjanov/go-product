package category

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/db"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

var (
	columns = []string{"name", "description"}
)

func (r *CategoryRepo) Create(ctx context.Context, m *domains.Category) error {
	col := r.col

	now := time.Now()
	doc := bson.D{
		{"name", m.Name},
		{"description", m.Description},
		{"created_at", now},
		{"updated_at", now},
	}

	// Вставка документа
	insertResult, err := col.InsertOne(ctx, doc)
	if err != nil {
		return fmt.Errorf("create product mongo: %w", err)
	}

	err = col.FindOne(ctx, bson.M{"_id": insertResult.InsertedID}).Decode(m)
	if err != nil {
		return fmt.Errorf("decode product mongo: %w", err)
	}

	return nil
}

func (r *CategoryRepo) Get(ctx context.Context, ID string) (*domains.Category, error) {
	col := r.col
	objID, _ := primitive.ObjectIDFromHex(ID)
	filter := bson.M{"_id": objID} //filter := bson.D{{"name", "Bob"}}
	m := &domains.Category{}
	err := col.FindOne(ctx, filter).Decode(m)
	if err != nil {
		return nil, fmt.Errorf("get category mongo: %w", err)
	}
	return m, nil
}

func (r *CategoryRepo) Update(
	ctx context.Context,
	m *domains.Category,
	i *CategoryInputOptional,
) error {
	col := r.col
	//filter := bson.D{{"name", "Alan"}}
	filter := bson.M{"_id": m.ID}

	updateColumns := bson.M{}
	if i.Name != nil {
		updateColumns["name"] = *i.Name
	}
	if i.Description != nil {
		if string(i.Description) == "null" {
			updateColumns["description"] = nil
		} else {
			var DescriptionString string
			_ = json.Unmarshal(i.Description, &DescriptionString)
			updateColumns["description"] = DescriptionString
		}
	}
	if len(updateColumns) == 0 {
		return nil
	}
	updateColumns["updated_at"] = time.Now()
	update := bson.M{
		"$set": updateColumns,
	}
	/*result, err := col.UpdateOne(ctx, filter, update)
	result.MatchedCount, result.ModifiedCount*/

	opts := options.FindOneAndUpdate().
		SetReturnDocument(options.After)
	if err := col.FindOneAndUpdate(ctx, filter, update, opts).Decode(m); err != nil {
		if err != nil {
			return fmt.Errorf("update category mongo: %w", err)
		}
	}
	return nil
}

func (r *CategoryRepo) Delete(ctx context.Context, m *domains.Category) error {
	col := r.col
	filter := bson.M{"_id": m.ID}

	_, err := col.DeleteOne(ctx, filter) //result.DeletedCount
	if err != nil {
		return fmt.Errorf("delete category mongo: %w", err)
	}
	return nil
}

func (r *CategoryRepo) List(
	ctx context.Context,
	f *CategoryFilter,
	s *db.Sort,
	p *db.PaginationRequest,
) ([]*domains.Category, error) {
	list := []*domains.Category{}
	col := r.col
	opts := options.Find()

	opts.SetLimit(int64(p.PageSize))
	opts.SetSkip(int64(p.PageSize * p.PageNumber))

	filter := r.where(f)

	if s.SortField != "" {
		if s.SortDirection == db.SORT_DESC {
			opts.SetSort(bson.M{s.SortField: -1})
		} else {
			opts.SetSort(bson.M{s.SortField: 1})
		}
	}

	cur, err := col.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("list category mongo: %w", err)
	}
	defer cur.Close(ctx)

	for cur.Next(ctx) {
		var m domains.Category
		if err := cur.Decode(&m); err != nil {
			return nil, fmt.Errorf("list decode category mongo: %w", err)
		}
		list = append(list, &m)
	}
	if err := cur.Err(); err != nil {
		return nil, fmt.Errorf("list decode categories mongo: %w", err)
	}

	return list, nil
}

func (r *CategoryRepo) Count(
	ctx context.Context,
	f *CategoryFilter,
) (int, error) {
	filter := r.where(f)

	count, err := r.col.CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("count category mongo: %w", err)
	}

	return int(count), nil
}

func (r *CategoryRepo) where(f *CategoryFilter) bson.D {
	filter := bson.D{}

	//filter := bson.D{{"name", "Bob"}}
	//filter := bson.D{bson.E{"name", "Bob"}}
	//filter := bson.D{bson.E{Key: "name", Value: "Bob"}}
	if f.ID != nil {
		filter = append(filter, bson.E{"_id", *f.ID})
	}
	if f.Name != nil {
		filter = append(filter, bson.E{"name", bson.D{
			{"$regex", *f.Name},
			{"$options", "i"},
		}})
		//filter = append(filter, bson.E{Key: "name", Value: *f.Name})
	}
	if f.Description != nil {
		filter = append(filter, bson.E{"description", bson.D{
			{"$regex", *f.Description},
			{"$options", "i"},
		}})
	}

	return filter
}
