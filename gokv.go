package gokv

import (
	"gokv/src/kv"
)

type KV = kv.KV

func CrateKV() *KV {
	return kv.CrateKV()
}
