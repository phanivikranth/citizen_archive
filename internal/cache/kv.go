package cache

import (
	"encoding/json"
	"fmt"

	"github.com/syumai/workers/cloudflare/kv"

	"citizen_archive/internal/config"
)

type SessionData struct {
	UserID    int64 `json:"user_id"`
	ExpiresAt int64 `json:"expires_at"`
}

type KV struct {
	namespace string
}

func NewKV(namespace string) (*KV, error) {
	if namespace == "" {
		namespace = config.KVBinding
	}
	return &KV{namespace: namespace}, nil
}

func (c *KV) ns() (*kv.Namespace, error) {
	return kv.NewNamespace(c.namespace)
}

func (c *KV) GetSession(sessionID string) (*SessionData, error) {
	if sessionID == "" {
		return nil, nil
	}
	ns, err := c.ns()
	if err != nil {
		return nil, err
	}
	raw, err := ns.GetString(config.SessionKVPrefix+sessionID, nil)
	if err != nil || raw == "" {
		return nil, err
	}
	var data SessionData
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *KV) CacheGet(key string) (string, error) {
	ns, err := c.ns()
	if err != nil {
		return "", err
	}
	return ns.GetString("cache:"+key, nil)
}

func (c *KV) CachePut(key, value string, ttlSeconds int) error {
	ns, err := c.ns()
	if err != nil {
		return err
	}
	opts := &kv.PutOptions{ExpirationTTL: ttlSeconds}
	return ns.PutString("cache:"+key, value, opts)
}

func SessionKey(id string) string {
	return fmt.Sprintf("%s%s", config.SessionKVPrefix, id)
}
