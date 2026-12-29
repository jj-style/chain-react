package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j/dbtype"
	log "github.com/sirupsen/logrus"
)

// match p=allShortestPaths((a:Actor{id: 3})-[:ACTED_IN*..10]-(b:Actor{id:2})) return p
// https://gist.github.com/innat/e59b71ad58b095e618a780091189cd79
// match p=(a:Actor{id: 3})-[:ACTED_IN*1..4]-(b:Actor{id:4}) return p limit 3

type Neo4jRepository struct {
	log    *log.Logger
	driver neo4j.DriverWithContext
}

func NewNeo4jRepository(driver neo4j.DriverWithContext) *Neo4jRepository {
	return &Neo4jRepository{
		driver: driver,
		log:    log.StandardLogger(),
	}
}

// General
func (n *Neo4jRepository) Migrate() error {
	return nil
}

// Actors
func (n *Neo4jRepository) CreateActor(actor Actor) (*Actor, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeWrite,
	})
	defer func() {
		session.Close(ctx)
	}()

	created, err := session.
		ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
			result, err := tx.Run(ctx, "MERGE (a:Actor {id: $id, name: $name}) RETURN a", map[string]any{
				"id":   actor.Id,
				"name": actor.Name,
			})
			if err != nil {
				return nil, err
			}

			if result.Next(ctx) {
				itemNode, _, err := neo4j.GetRecordValue[neo4j.Node](result.Record(), "a")
				if err != nil {
					return nil, fmt.Errorf("could not find node a")
				}
				id, err := neo4j.GetProperty[int64](itemNode, "id")
				if err != nil {
					return nil, err
				}
				name, err := neo4j.GetProperty[string](itemNode, "name")
				if err != nil {
					return nil, err
				}
				return &Actor{Id: int(id), Name: name}, nil
			}

			return nil, result.Err()
		})
	if err != nil {
		return nil, err
	}
	return created.(*Actor), nil
}

func (n *Neo4jRepository) AllActors() ([]Actor, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeRead,
	})
	defer func() {
		session.Close(ctx)
	}()

	results, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, err := tx.Run(
			ctx,
			`MATCH (a:Actor) RETURN a`,
			nil,
		)
		if err != nil {
			return nil, err
		}

		actors := make([]Actor, 0)

		for res.Next(ctx) {
			node, _, err := neo4j.GetRecordValue[neo4j.Node](res.Record(), "a")
			if err != nil {
				return nil, fmt.Errorf("could not find actor node a")
			}
			actor, err := actorFromNode(node)
			if err != nil {
				return nil, err
			}
			actors = append(actors, *actor)
		}
		return actors, nil
	})
	if err != nil {
		return []Actor{}, err
	}
	return results.([]Actor), nil
}

func (n *Neo4jRepository) DeleteActor(id int64) error {
	return nil
}

func (n *Neo4jRepository) SearchActorName(name string) (*Actor, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeRead,
	})
	defer func() {
		session.Close(ctx)
	}()

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, err := tx.Run(
			ctx,
			`MATCH (a:Actor {name: $name}) RETURN a`,
			map[string]any{
				"name": name,
			},
		)
		if err != nil {
			return nil, err
		}

		if res.Next(ctx) {
			node, _, err := neo4j.GetRecordValue[neo4j.Node](res.Record(), "a")
			if err != nil {
				return nil, fmt.Errorf("could not find actor node a")
			}
			actor, err := actorFromNode(node)
			if err != nil {
				return nil, fmt.Errorf("could not create actor from node: %v", err)
			}
			return actor, nil
		}

		return nil, fmt.Errorf("no actors found with name '%s'", name)
	})
	if err != nil {
		return nil, err
	}
	return result.(*Actor), nil
}

func (n *Neo4jRepository) LatestActor() (*Actor, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeRead,
	})
	defer func() {
		session.Close(ctx)
	}()

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, err := tx.Run(
			ctx,
			`match (a:Actor) return a order by a.id desc limit 1`,
			nil,
		)
		if err != nil {
			return nil, err
		}

		if res.Next(ctx) {
			node, _, err := neo4j.GetRecordValue[neo4j.Node](res.Record(), "a")
			if err != nil {
				return nil, err
			}
			return actorFromNode(node)
		} else {
			return nil, ErrNotExists
		}
	})
	if err != nil {
		return &Actor{}, err
	}
	return result.(*Actor), nil
}

func (n *Neo4jRepository) RandomActor() (*Actor, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeRead,
	})
	defer func() {
		session.Close(ctx)
	}()

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, err := tx.Run(
			ctx,
			`match (a:Actor) RETURN a ORDER BY rand() LIMIT 1`,
			nil,
		)
		if err != nil {
			return nil, err
		}

		if res.Next(ctx) {
			node, _, err := neo4j.GetRecordValue[neo4j.Node](res.Record(), "a")
			if err != nil {
				return nil, err
			}
			return actorFromNode(node)
		} else {
			return nil, errors.New("no actors found")
		}
	})
	if err != nil {
		return &Actor{}, err
	}
	return result.(*Actor), nil
}

func (n *Neo4jRepository) RandomActorNotId(id int) (*Actor, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeRead,
	})
	defer func() {
		session.Close(ctx)
	}()

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, err := tx.Run(
			ctx,
			`MATCH (a:Actor) WHERE a.id <> $id RETURN a ORDER BY rand() LIMIT 1`,
			map[string]any{
				"id": id,
			},
		)
		if err != nil {
			return nil, err
		}

		if res.Next(ctx) {
			node, _, err := neo4j.GetRecordValue[neo4j.Node](res.Record(), "a")
			if err != nil {
				return nil, err
			}
			return actorFromNode(node)
		} else {
			return nil, errors.New("no actors found")
		}
	})
	if err != nil {
		return &Actor{}, err
	}
	return result.(*Actor), nil
}

// Movies
func (n *Neo4jRepository) CreateMovie(movie Movie) (*Movie, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeWrite,
	})
	defer func() {
		session.Close(ctx)
	}()

	created, err := session.
		ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
			result, err := tx.Run(ctx, "MERGE (m:Movie {id: $id, title: $title}) RETURN m", map[string]any{
				"id":    movie.Id,
				"title": movie.Title,
			})
			if err != nil {
				return nil, err
			}

			if result.Next(ctx) {
				itemNode, _, err := neo4j.GetRecordValue[neo4j.Node](result.Record(), "m")
				if err != nil {
					return nil, fmt.Errorf("could not find node n")
				}
				id, err := neo4j.GetProperty[int64](itemNode, "id")
				if err != nil {
					return nil, err
				}
				title, err := neo4j.GetProperty[string](itemNode, "title")
				if err != nil {
					return nil, err
				}
				return &Movie{Id: int(id), Title: title}, nil
			}

			return nil, result.Err()
		})
	if err != nil {
		return nil, err
	}

	return created.(*Movie), nil
}

func (n *Neo4jRepository) AllMovies() ([]Movie, error) {
	return []Movie{}, nil
}

func (n *Neo4jRepository) DeleteMovie(id int64) error {
	return nil
}

// Credits
func (n *Neo4jRepository) CreateCredit(credit CreditIn) (*CreditIn, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeWrite,
	})
	defer func() {
		session.Close(ctx)
	}()

	_, err := session.
		ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
			_, err := tx.Run(
				ctx,
				`MATCH (a:Actor {id: $actorId}), (m:Movie {id: $movieId})
				 WHERE a.id IS NOT NULL AND m.id IS NOT NULL
				 CREATE (a)-[:ACTED_IN {character: $character, id: $creditId, cost: 1}]->(m)`,
				map[string]any{
					"actorId":   credit.ActorId,
					"movieId":   credit.MovieId,
					"creditId":  credit.CreditId,
					"character": credit.Character,
				},
			)
			if err != nil {
				return nil, err
			}
			return nil, err
		})
	if err != nil {
		return nil, err
	}
	n.log.Printf("====++> created credit %+v\n", credit)

	return &credit, nil
}

func (n *Neo4jRepository) AllCredits() ([]Credit, error) {
	return []Credit{}, nil
}

func (n *Neo4jRepository) Verify(c Chain) (bool, error) {
	_, err := n.VerifyWithEdges(c)
	if err != nil {
		return false, err
	}
	return err == nil, err
}

func (n *Neo4jRepository) VerifyWithEdges(c Chain) ([]*Edge, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeRead,
	})
	defer func() {
		session.Close(ctx)
	}()

	edges := make([]*Edge, 0, len(c))

	for i := 0; i < len(c)-1; i++ {
		from := c[i]
		to := c[i+1]

		n.log.Infof("verifying edge between %d and %d", from, to)

		edge, err := neo4j.ExecuteRead(ctx, session, func(tx neo4j.ManagedTransaction) (*Edge, error) {
			res, err := tx.Run(ctx, `MATCH (src:Actor {id: $src})-[r1:ACTED_IN]-(movie:Movie)-[r2:ACTED_IN]-(dest:Actor {id: $dest})
				RETURN src, r1 AS srcEdge, movie, dest, r2 AS destEdge
				ORDER BY movie.id, r1.id, r2.id`, map[string]any{
				"src":  from,
				"dest": to,
			})
			if err != nil {
				return nil, err
			}
			return readEdge(ctx, res)
		})
		if err != nil {
			return []*Edge{}, err
		}
		if edge == nil {
			return edges, fmt.Errorf("neighbour %d not found adjacent to %d", to, from)
		}
		edges = append(edges, edge)
	}

	return edges, nil
}

// Each adjacent pair counts as one step, regardless of how many films they share.
func readEdge(ctx context.Context, res neo4j.ResultWithContext) (*Edge, error) {
	var edge *Edge
	seen := make(map[int]bool)
	for res.Next(ctx) {
		record := res.Record()
		node, _, err := neo4j.GetRecordValue[neo4j.Node](record, "movie")
		if err != nil {
			return nil, err
		}
		movie, err := movieFromNode(node)
		if err != nil {
			return nil, err
		}
		// Multiple credits for the same movie can produce several rows.
		if seen[movie.Id] {
			continue
		}
		seen[movie.Id] = true

		src, err := creditFromRecord(record, "src", *movie)
		if err != nil {
			return nil, err
		}
		dest, err := creditFromRecord(record, "dest", *movie)
		if err != nil {
			return nil, err
		}
		if edge == nil {
			edge = &Edge{Src: src, Dest: dest}
		} else {
			edge.Alternatives = append(edge.Alternatives, MovieMatch{Src: src, Dest: dest})
		}
	}
	if err := res.Err(); err != nil {
		return nil, err
	}
	return edge, nil
}

func (n *Neo4jRepository) GetGraph(length int, nodes ...int) ([]dbtype.Path, error) {
	ctx := context.TODO()
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{
		AccessMode: neo4j.AccessModeRead,
	})
	defer func() {
		session.Close(ctx)
	}()

	nodeIds := make([]string, 0, len(nodes))
	for _, n := range nodes {
		nodeIds = append(nodeIds, fmt.Sprint(n))
	}

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		// https://neo4j.com/developer/kb/all-shortest-paths-between-set-of-nodes/
		query := fmt.Sprintf(`MATCH (n:Actor) where n.id IN [%s]
							  WITH collect(n) as nodes
							  UNWIND nodes as n
							  UNWIND nodes as m
							  WITH * WHERE n.id < m.id
							  MATCH p = allShortestPaths( (n)-[*..%d]-(m) )
							  RETURN p`,
			strings.Join(nodeIds, ", "),
			4,
		)
		// fmt.Println(query)
		runTimer := time.Now()
		res, err := tx.Run(ctx, query, nil)
		if err != nil {
			return nil, err
		}
		n.log.Debugf("ran get graph query in %s", time.Since(runTimer))
		parseRecordsTimer := time.Now()
		records := make([]dbtype.Path, 0, 100)
		for res.Next(ctx) {
			path, ok := res.Record().Get("p")
			if !ok {
				return nil, errors.New("could not get path from record")
			}
			records = append(records, path.(dbtype.Path))
		}
		if len(records) == 0 {
			return records, errors.New("no path found")
		}
		n.log.Debugf("parsed graph records in %s", time.Since(parseRecordsTimer))
		return records, nil
	})
	if err != nil {
		return nil, err
	}
	return result.([]dbtype.Path), nil
}

func actorFromNode(node dbtype.Node) (*Actor, error) {
	id, err := neo4j.GetProperty[int64](node, "id")
	if err != nil {
		return nil, err
	}
	name, err := neo4j.GetProperty[string](node, "name")
	if err != nil {
		return nil, err
	}
	return &Actor{
		Id:   int(id),
		Name: name,
	}, nil
}

func movieFromNode(node dbtype.Node) (*Movie, error) {
	id, err := neo4j.GetProperty[int64](node, "id")
	if err != nil {
		return nil, err
	}
	title, err := neo4j.GetProperty[string](node, "title")
	if err != nil {
		return nil, err
	}
	return &Movie{
		Id:    int(id),
		Title: title,
	}, nil
}

func creditFromRecord(record *neo4j.Record, side string, movie Movie) (Credit, error) {
	node, _, err := neo4j.GetRecordValue[neo4j.Node](record, side)
	if err != nil {
		return Credit{}, err
	}
	actor, err := actorFromNode(node)
	if err != nil {
		return Credit{}, err
	}
	rel, _, err := neo4j.GetRecordValue[neo4j.Relationship](record, side+"Edge")
	if err != nil {
		return Credit{}, err
	}
	character, err := neo4j.GetProperty[string](rel, "character")
	if err != nil {
		return Credit{}, err
	}
	id, err := neo4j.GetProperty[string](rel, "id")
	if err != nil {
		return Credit{}, err
	}
	return Credit{Actor: *actor, Movie: movie, Character: character, CreditId: id}, nil
}
