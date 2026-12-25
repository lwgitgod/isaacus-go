package isaacus_test

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/lwgitgod/isaacus-go"
)

func ExampleEmbeddingsResource_Create() {
	client, err := isaacus.NewClient(isaacus.ClientOptions{}) // reads ISAACUS_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	response, err := client.Embeddings.Create(context.Background(), isaacus.EmbeddingCreateParams{
		Model: isaacus.EmbeddingModelKanon25Embedder,
		Texts: isaacus.Texts(
			"Are restraints of trade enforceable under English law?",
			"What is a non-compete clause?",
		),
		Task: isaacus.Some(isaacus.EmbeddingTaskRetrievalQuery),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(response.Embeddings))
}

func ExampleEnrichmentsResource_Create() {
	client, err := isaacus.NewClient(isaacus.ClientOptions{})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	response, err := client.Enrichments.Create(context.Background(), isaacus.EnrichmentCreateParams{
		Model:            isaacus.EnrichmentModelKanon2Enricher,
		Texts:            isaacus.Text("1. Definitions\nIn this Act, ..."),
		OverflowStrategy: isaacus.Some(isaacus.EnrichmentOverflowStrategyAuto),
	})
	if err != nil {
		log.Fatal(err)
	}
	document := response.Results[0].Document
	for _, person := range document.Persons {
		fmt.Println(person.Role, person.Name.Decode(document.Text))
	}
}

func ExampleUniversalResource_Create() {
	client, err := isaacus.NewClient(isaacus.ClientOptions{})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	response, err := client.Classifications.Universal.Create(context.Background(), isaacus.UniversalCreateParams{
		Model: isaacus.UniversalClassificationModelKanonUniversalClassifier,
		Query: "This is a confidentiality clause.",
		Texts: []string{"I agree not to tell anyone about the document."},
		ChunkingOptions: isaacus.Some(isaacus.ChunkingOptions{
			Size:          isaacus.Some(512),
			OverlapRatio:  isaacus.Some(0.1),
			OverlapTokens: isaacus.Null[int](),
		}),
	})
	var rateLimit *isaacus.RateLimitError
	var status *isaacus.APIStatusError
	var connection *isaacus.APIConnectionError
	switch {
	case errors.As(err, &rateLimit):
		log.Fatal("a 429 was received; back off a bit")
	case errors.As(err, &status):
		log.Fatal(status.StatusCode, status.Body)
	case errors.As(err, &connection):
		log.Fatal("the server could not be reached: ", connection.Cause)
	case err != nil:
		log.Fatal(err)
	}
	fmt.Println(response.Classifications[0].Score)
}
