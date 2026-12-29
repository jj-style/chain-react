package db

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type edgeRows struct {
	neo4j.ResultWithContext
	rows []*neo4j.Record
	err  error
	pos  int
}

func (r *edgeRows) Next(context.Context) bool {
	r.pos++
	return r.pos <= len(r.rows)
}

func (r *edgeRows) Record() *neo4j.Record { return r.rows[r.pos-1] }
func (r *edgeRows) Err() error            { return r.err }

func sharedMovie(id int64, title, srcRole, destRole string) *neo4j.Record {
	return &neo4j.Record{
		Keys: []string{"src", "srcEdge", "movie", "dest", "destEdge"},
		Values: []any{
			neo4j.Node{Props: map[string]any{"id": int64(1), "name": "A"}},
			neo4j.Relationship{Props: map[string]any{"id": "a-" + srcRole, "character": srcRole}},
			neo4j.Node{Props: map[string]any{"id": id, "title": title}},
			neo4j.Node{Props: map[string]any{"id": int64(2), "name": "B"}},
			neo4j.Relationship{Props: map[string]any{"id": "b-" + destRole, "character": destRole}},
		},
	}
}

func TestReadEdgeIncludesEachSharedMovieOnce(t *testing.T) {
	result := &edgeRows{rows: []*neo4j.Record{
		sharedMovie(10, "First", "Pilot", "Doctor"),
		sharedMovie(10, "First", "Extra", "Doctor"),
		sharedMovie(20, "Second", "Driver", "Cook"),
		sharedMovie(30, "Second", "Chef", "Sailor"),
	}}

	edge, err := readEdge(context.Background(), result)
	require.NoError(t, err)
	require.NotNil(t, edge)
	assert.Equal(t, 10, edge.Src.Movie.Id)
	assert.Equal(t, "Pilot", edge.Src.Character)
	assert.Equal(t, "Doctor", edge.Dest.Character)
	require.Len(t, edge.Alternatives, 2)
	second := edge.Alternatives[0]
	assert.Equal(t, Movie{Id: 20, Title: "Second"}, second.Src.Movie)
	assert.Equal(t, second.Src.Movie, second.Dest.Movie)
	assert.Equal(t, edge.Src.Actor, second.Src.Actor)
	assert.Equal(t, edge.Dest.Actor, second.Dest.Actor)
	assert.Equal(t, "Driver", second.Src.Character)
	assert.Equal(t, "Cook", second.Dest.Character)
	assert.Equal(t, "a-Driver", second.Src.CreditId)
	assert.Equal(t, "b-Cook", second.Dest.CreditId)
	assert.Equal(t, 30, edge.Alternatives[1].Src.Movie.Id)
}

func TestReadEdgeSingleMovieKeepsOriginalJSONShape(t *testing.T) {
	result := &edgeRows{rows: []*neo4j.Record{sharedMovie(10, "First", "Pilot", "Doctor")}}
	edge, err := readEdge(context.Background(), result)
	require.NoError(t, err)
	data, err := json.Marshal(edge)
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))
	assert.Contains(t, fields, "src")
	assert.Contains(t, fields, "dest")
	assert.NotContains(t, fields, "alternatives")
}

func TestReadEdgeNoMatch(t *testing.T) {
	edge, err := readEdge(context.Background(), &edgeRows{})
	require.NoError(t, err)
	assert.Nil(t, edge)
}

func TestReadEdgeStreamError(t *testing.T) {
	result := &edgeRows{
		rows: []*neo4j.Record{sharedMovie(10, "First", "Pilot", "Doctor")},
		err:  errors.New("read interrupted"),
	}
	edge, err := readEdge(context.Background(), result)
	require.ErrorIs(t, err, result.err)
	assert.Nil(t, edge)
}

func TestReadEdgeInvalidCredit(t *testing.T) {
	row := sharedMovie(10, "First", "Pilot", "Doctor")
	row.Values[4] = neo4j.Relationship{Props: map[string]any{"id": "missing-character"}}
	edge, err := readEdge(context.Background(), &edgeRows{rows: []*neo4j.Record{row}})
	require.Error(t, err)
	assert.Nil(t, edge)
}
