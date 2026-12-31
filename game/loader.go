package game

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"go.yaml.in/yaml/v3"
)

var DataRouter = map[string]any{} // object router for data loading
var DataLoaded = map[string]any{} // storage for loaded data

var MakeRouter = map[string](func() any){} // storage with constructors for patterns

var LoadMap = [][]byte{} // storage for loaded data

var (
	ErrNoObj   = errors.New("unknown object id")
	ErrAidHas  = errors.New("algorithm ID already declared")
	ErrLNumOut = errors.New("declared LNum is out of algorithm bel lines set")
)

func Routed(id string) (obj any, ok bool) {
	if obj, ok = DataRouter[id]; ok {
		return
	}
	var err error
	var p1 = strings.IndexByte(id, '/')
	var p2 = p1 + 1 + strings.IndexByte(id[p1+1:], '/')
	var root = id[:p2]
	var suff = id[p2:]
	var ai = AlgMap[root]
	for _, a := range ai.Aliases {
		var aid = a.ID()
		var rid = aid + suff
		for pattern, f := range MakeRouter {
			if ok, err = doublestar.Match(pattern, rid); ok {
				obj = f()
				return
			}
			if err != nil {
				panic(err)
			}
		}
	}
	return
}

// ReadChain reads and decodes a sequence of objects from a stream.
// Each object is identified by a string id, followed by its YAML representation.
// The objects are looked up in the DataRouter map.
// If an object implements the Clearer interface, its Clear method is called before decoding.
func ReadChain(r io.Reader) (count int, err error) {
	type Clearer interface {
		Clear()
	}

	var dec = yaml.NewDecoder(r)
	for {
		var id string
		if err = dec.Decode(&id); err != nil {
			if errors.Is(err, io.EOF) {
				err = nil
			}
			return
		}

		var obj, ok = Routed(id)
		if !ok {
			err = fmt.Errorf("%w: %s", ErrNoObj, id)
			return
		}
		if v, ok := obj.(Clearer); ok {
			v.Clear()
		}
		if err = dec.Decode(obj); err != nil {
			return
		}
		DataLoaded[id] = obj
		count++
	}
}

// MustReadChain is like ReadChain but panics if an error occurs.
func MustReadChain(r io.Reader) (count int) {
	var err error
	if count, err = ReadChain(r); err != nil {
		panic(err)
	}
	return
}
