package base

import (
	"context"
	"encoding/json"
	"time"

	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	m "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/models"
)

const Collection = "base"

type Base struct {
	ID        interface{} `json:"_id,omitempty"`
	CreatedAt *time.Time  `json:"createdAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
	UpdatedAt *time.Time  `json:"updatedAt,omitempty" example:"2024-01-01T00:00:00+08:00" url:"-"`
}

func (p *Base) Unmarshal(mdl m.Model) error {
	bytes, err := json.Marshal(mdl.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, p)
	if err != nil {
		return err
	}
	return nil
}

func UnmarshalArray(datas *[]Base, mdl m.Model) error {
	bytes, err := json.Marshal(mdl.Data)
	if err != nil {
		return err
	}
	err = json.Unmarshal(bytes, datas)
	if err != nil {
		return err
	}
	return nil
}

func FindById(ctx context.Context, id string) (data Base, err error) {
	data = Base{}
	mdl := m.Model{
		Collection: Collection,
		Data:       Base{ID: id},
		Context:    ctx,
	}
	err = mdl.Find(false)
	if err != nil {
		return
	}
	data.Unmarshal(mdl)
	if err != nil {
		return
	}

	return
}

func FindByIds(ctx context.Context, mi m.MultipleId) (data []Base, err error) {
	data = []Base{}
	mdl := m.Model{
		Collection: Collection,
		Data:       mi,
		Context:    ctx,
		Projection: mi.Projection,
		Pagination: mi.Meta,
	}
	err = mdl.FindByIds()
	if err != nil {
		return
	}
	UnmarshalArray(&data, mdl)
	return
}

func FindOneByFilter(ctx context.Context, filter Base) (data Base, err error) {
	data = Base{}
	mdl := m.Model{
		Collection: Collection,
		Data:       filter,
		Context:    ctx,
	}
	err = mdl.Find(true)
	if err != nil {
		return
	}
	data.Unmarshal(mdl)
	if err != nil {
		return
	}
	return
}

func FindMany(ctx context.Context, filter Base, meta *h.SortPagination) (data []Base, err error) {
	data = []Base{}
	mdl := m.Model{
		Collection: Collection,
		Data:       filter,
		Context:    ctx,
		Pagination: meta,
	}
	err = mdl.FindMany()
	if err != nil {
		return
	}
	err = UnmarshalArray(&data, mdl)
	if err != nil {
		return
	}
	return
}

func FindRaw(ctx context.Context, rawQuery m.RawData) (data []Base, err error) {
	mdl := m.Model{
		Collection: Collection,
		Data:       rawQuery.Data,
		Context:    ctx,
		Pagination: rawQuery.Meta,
		Projection: rawQuery.Projection,
	}
	err = mdl.Raw()
	if err != nil {
		return
	}

	err = UnmarshalArray(&data, mdl)
	if err != nil {
		return
	}
	return
}

func (data *Base) Insert(ctx context.Context) (err error) {
	data.ID = nil // discard ID in request

	mdl := m.Model{
		Collection: Collection,
		Data:       data,
		Context:    ctx,
	}
	err = mdl.Save()
	if err != nil {
		return
	}

	data.Unmarshal(mdl)

	return
}

func InsertMany(ctx context.Context, input []Base) (ret []Base, err error) {
	tempArr := []interface{}{}
	now := time.Now()
	// reverse loop to insert retain format that the variants were placed
	for i := len(input) - 1; i >= 0; i-- {
		// clear and set data
		input[i].ID = nil
		input[i].CreatedAt = &now
		input[i].UpdatedAt = &now

		tempArr = append(tempArr, m.DataIdToObjectId(input[i]))
	}

	mdl := m.Model{
		Collection: Collection,
		DataArray:  tempArr,
		Context:    ctx,
	}
	ids := mdl.InsertMany()
	res := m.RawData{Data: m.BsonMap{"_id": m.BsonMap{"$in": ids}}, Meta: &h.SortPagination{}}
	return FindRaw(ctx, res)
}

func Update(ctx context.Context, ID string, input Base) (pt Base, err error) {
	data := Base{ID: ID}
	mdl := m.Model{
		Collection: Collection,
		Data:       data,
		Context:    ctx,
	}

	err = mdl.Find(false)
	if err != nil {
		return
	}
	data.Unmarshal(mdl)

	bytes, err := json.Marshal(input)
	if err != nil {
		return
	}

	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return
	}

	mdl = m.Model{
		Collection: Collection,
		Data:       data,
		Context:    ctx,
	}
	err = mdl.Save()
	if err != nil {
		return
	}

	pt, err = FindById(ctx, ID)
	return
}

func UpdateMany(ctx context.Context, filter m.BsonMap, data m.BsonMap) (count int64, err error) {
	umd := m.UpdateOneManyData{
		Data:   data,
		Filter: filter,
	}
	mdl := m.Model{
		Collection: Collection,
		Data:       umd,
		Context:    ctx,
	}
	mc, err := mdl.UpdateMany()
	if err != nil {
		return 0, nil
	}
	return mc, nil
}

func DeleteById(ctx context.Context, ID string) error {
	mdl := m.Model{
		Collection: Collection,
		Data:       Base{ID: ID},
		Context:    ctx,
	}
	return mdl.Delete()
}

func DeleteManyById(ctx context.Context, ids []string) error {
	mdl := m.Model{
		Collection: Collection,
		Data:       m.MultipleId{ID: ids},
		Context:    ctx,
	}
	return mdl.DeleteMany()
}
