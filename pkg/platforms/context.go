package platforms

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vmihailenco/msgpack/v5"
)

type Context struct {
	VarsSer map[string][]byte `msgpack:"varsser,omitempty"`
	Vars    map[string]any    `msgpack:"vars,omitempty"`
}

func (c Context) GenKey() string {
	return uuid.Must(uuid.NewV7()).String()
}

func (c Context) MillisNow() int64 {
	return time.Now().UTC().UnixMilli()
}

func (c Context) SetVar(name string, value any) {
	c.Vars[name] = value
}

func GetVarNoPanic(c Context, name string) (any, error) {
	if v, ok := c.Vars[name]; ok {
		return v, nil
	}

	data, ok := c.VarsSer[name]
	if !ok {
		return nil, &PlatformVarDoesNotExistError{
			VarName: name,
		}
	}

	var value any
	err := msgpack.Unmarshal(data, &value)
	if err != nil {
		return nil, &PlatformError{
			Message: fmt.Sprintf("unable to unmarshal variable %s", name),
			Err:     err,
		}
	}

	c.Vars[name] = value

	return value, nil
}

func GetVar[T any](c Context, name string) T {
	value, err := GetVarNoPanic(c, name)
	if err != nil {
		panic(err.Error())
	}

	return value.(T)
}

func GetError(c Context, name string) *string {
	if v, ok := c.Vars[name]; ok {
		if v == nil {
			return nil
		}

		return v.(*string)
	}

	data, ok := c.VarsSer[name]
	if !ok || len(data) == 0 {
		return nil
	}

	var value *string
	err := msgpack.Unmarshal(data, &value)
	if err != nil {
		panic(fmt.Sprintf("unable to unmarshal error variable %s: %v", name, err))
	}

	c.Vars[name] = value

	return value
}
