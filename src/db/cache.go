package db

import (
	lru "github.com/hashicorp/golang-lru"
)

type Cache struct {
	lru *lru.Cache
}

func NewCache(size int) (*Cache, error) {
	l, err := lru.New(size)
	if err != nil {
		return nil, err
	}
	return &Cache{lru: l}, nil
}

func (c *Cache) Get(uid string) (Order, bool) {
	if v, ok := c.lru.Get(uid); ok {
		return v.(Order), true
	}
	return Order{}, false
}

func (c *Cache) Set(uid string, o Order) {
	c.lru.Add(uid, o)
}
