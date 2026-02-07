package persistence

import (
	"context"
	"errors"
	"ms1/internal/domain/aggregates"
	"ms1/internal/domain/entities"
	"ms1/internal/domain/valueobjects"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoDBDocumentRepository struct {
	collection *mongo.Collection
}

func NewMongoDBDocumentRepository(db *mongo.Database) *MongoDBDocumentRepository {
	return &MongoDBDocumentRepository{
		collection: db.Collection("documents"),
	}
}

type documentModel struct {
	ID                string          `bson:"_id"`
	UUID              string          `bson:"uuid"`
	IssuerRUC         string          `bson:"issuer_ruc"`
	ReceiverRUC       string          `bson:"receiver_ruc"`
	IssuedAt          time.Time       `bson:"issued_at"`
	TotalWithoutTaxes float64         `bson:"total_without_taxes"`
	TotalIGV          float64         `bson:"total_igv"`
	Total             float64         `bson:"total"`
	Items             []itemModel     `bson:"items"`
	Validation        validationModel `bson:"validation"`
}

type itemModel struct {
	Description string  `bson:"description"`
	UnitPrice   float64 `bson:"unit_price"`
	Quantity    int     `bson:"quantity"`
	TotalPrice  float64 `bson:"total_price"`
	IGVTotal    float64 `bson:"igv_total"`
}

type validationModel struct {
	ValidatedAt time.Time `bson:"validated_at,omitempty"`
	Signature   string    `bson:"signature,omitempty"`
	Status      string    `bson:"status"`
}

func (r *MongoDBDocumentRepository) Save(ctx context.Context, document *aggregates.Document) error {
	model := r.toModel(document)
	_, err := r.collection.InsertOne(ctx, model)
	return err
}

func (r *MongoDBDocumentRepository) FindByID(ctx context.Context, id string) (*aggregates.Document, error) {
	var model documentModel
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&model)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("document not found")
		}
		return nil, err
	}
	
	return r.toDomain(&model)
}

func (r *MongoDBDocumentRepository) FindByUUID(ctx context.Context, uuid string) (*aggregates.Document, error) {
	var model documentModel
	err := r.collection.FindOne(ctx, bson.M{"uuid": uuid}).Decode(&model)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("document not found")
		}
		return nil, err
	}
	
	return r.toDomain(&model)
}

func (r *MongoDBDocumentRepository) FindAll(ctx context.Context) ([]*aggregates.Document, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	
	var documents []*aggregates.Document
	for cursor.Next(ctx) {
		var model documentModel
		if err := cursor.Decode(&model); err != nil {
			return nil, err
		}
		
		doc, err := r.toDomain(&model)
		if err != nil {
			return nil, err
		}
		
		documents = append(documents, doc)
	}
	
	return documents, nil
}

func (r *MongoDBDocumentRepository) Update(ctx context.Context, document *aggregates.Document) error {
	model := r.toModel(document)
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": model.ID}, model)
	return err
}

func (r *MongoDBDocumentRepository) Delete(ctx context.Context, id string) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *MongoDBDocumentRepository) toModel(doc *aggregates.Document) *documentModel {
	items := make([]itemModel, 0, len(doc.Items()))
	for _, item := range doc.Items() {
		items = append(items, itemModel{
			Description: item.Description(),
			UnitPrice:   item.UnitPrice().Amount(),
			Quantity:    item.Quantity().Value(),
			TotalPrice:  item.TotalPrice().Amount(),
			IGVTotal:    item.IGVTotal().Amount(),
		})
	}
	
	return &documentModel{
		ID:                doc.ID().Value(),
		UUID:              doc.UUID(),
		IssuerRUC:         doc.IssuerRUC().Value(),
		ReceiverRUC:       doc.ReceiverRUC().Value(),
		IssuedAt:          doc.IssuedAt(),
		TotalWithoutTaxes: doc.TotalWithoutTaxes().Amount(),
		TotalIGV:          doc.TotalIGV().Amount(),
		Total:             doc.Total().Amount(),
		Items:             items,
		Validation: validationModel{
			ValidatedAt: doc.Validation().ValidatedAt(),
			Signature:   doc.Validation().Signature(),
			Status:      doc.Validation().Status().String(),
		},
	}
}

func (r *MongoDBDocumentRepository) toDomain(model *documentModel) (*aggregates.Document, error) {
	issuerRUC, err := valueobjects.NewRUC(model.IssuerRUC)
	if err != nil {
		return nil, err
	}
	
	receiverRUC, err := valueobjects.NewRUC(model.ReceiverRUC)
	if err != nil {
		return nil, err
	}
	
	items := make([]*entities.Item, 0, len(model.Items))
	for _, itemModel := range model.Items {
		unitPrice, _ := valueobjects.NewMoney(itemModel.UnitPrice)
		quantity, _ := valueobjects.NewQuantity(itemModel.Quantity)
		item, _ := entities.NewItem(itemModel.Description, unitPrice, quantity)
		items = append(items, item)
	}
	
	doc, err := aggregates.NewDocument(issuerRUC, receiverRUC, items)
	if err != nil {
		return nil, err
	}
	
	validation := entities.NewValidation()
	if model.Validation.Status == "Válido" {
		validation.MarkAsValid(model.Validation.Signature)
	} else if model.Validation.Status == "Inválido" {
		validation.MarkAsInvalid()
	}
	
	doc.UpdateValidation(validation)
	
	return doc, nil
}
