package night

import (
	"encoding/json"
	"io"
)

func encodeTo(w io.Writer, r Record) error { return json.NewEncoder(w).Encode(r) }
