package vector

import "context"

type Document struct {
	ID        string
	Content   string
	Metadata  map[string]string
	Embedding []float32
}

type Result struct {
	Document Document
	// Score is the similarity between the query vector and the stored
	// vector. Higher is more similar; 
	//	> 0.80   strongly related
	//	  0.60-0.80  related
	//	  0.40-0.60  weakly related
	//	  < 0.40   probably noise
	Score    float32
}

type Store interface {
	// Upsert inserts new documents or replaces existing ones by ID.
	UpsertDocument(ctx context.Context, doc []Document) error
	Query(ctx context.Context,embedding []float32, topK int) ([]Result, error) // this returns the topK most similar documents to the given embedding
	Delete(ctx context.Context, id []string) error 
	DeleteBySource(ctx context.Context, source string) error // this deletes all documents with the given source ( so that we can delete all documents from a specific source, like a specific PDF or website where we have tagged all the document under one tag like "external-source")
	Close() error  //// Close releases any underlying resources (DB pools, network
	// connections). 
}

