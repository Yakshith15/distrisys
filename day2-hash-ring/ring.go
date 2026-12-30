package hashring

import (
	"fmt"
	"crypto/sha256"
	"encoding/binary"
	"slices"
)


type Ring struct {
	vnodes int
	points []uint64
	owners map[uint64]string
}


func New(vnodes int) *Ring {
	return &Ring{
		vnodes: vnodes,
		points: make([]uint64, 0),
		owners: make(map[uint64]string),
	}
}

func (r *Ring) Add(node string){
	for i:=0; i<r.vnodes; i++{
		hsh:=hash(fmt.Sprintf("%s:%d", node, i))
		r.points = append(r.points, hsh)
		r.owners[hsh] = node
	}
	slices.Sort(r.points)
}

func (r *Ring) Remove(node string){
	for i:=0; i<r.vnodes; i++{
		delete(r.owners, hash(fmt.Sprintf("%s:%d", node, i)))
	}
	r.points = slices.DeleteFunc(r.points, func(p uint64) bool {
                _, ok := r.owners[p]
                return !ok
        })
}

func hash(s string) uint64 {
	hsh := sha256.Sum256([]byte(s))
	return binary.BigEndian.Uint64(hsh[:8])
}

func (r *Ring) Get(key string) string {
	if r.points == nil || len(r.points) == 0 {
		return ""
	}
	hsh := hash(key)
	i,_ := slices.BinarySearch(r.points, hsh)
	if i == len(r.points) {
		i = 0
	}
	return r.owners[r.points[i]]
}