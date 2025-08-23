package db

import (
	"database/sql"
	"errors"
	"fmt"
	"main/src/env"
	"main/src/utils"
	"strconv"

	"github.com/lib/pq"
)

type Store struct {
	db    *sql.DB
	cache *Cache
}

func fillCache(s *Store, size int) {
	rows, err := s.db.Query(`
	SELECT order_uid
	FROM orders
	ORDER BY date_created DESC
	LIMIT $1
	`, size)
	if err != nil {
		fmt.Printf("Cache | failed to fill cache on startup: \n\t%v\n", err)
		return
	}
	for rows.Next() {
		var uuid string
		err := rows.Scan(&uuid)
		if err != nil {
			fmt.Printf("Cache | failed to scan order_uid on startup: \n\t%v\n", err)
			return
		}
		order, err := s.Order(uuid)
		if err != nil {
			fmt.Printf("Cache | failed to get order %s: \n\t%v\n", uuid, err)
			return
		}
		s.cache.Set(uuid, order)
	}
}

func NewStore(db *sql.DB) (*Store, error) {
	size, err := strconv.Atoi(env.GetOrDefault("CACHE_SIZE", "1000"))
	if err != nil {
		return &Store{}, err
	}
	cache, err := NewCache(size)
	if err != nil {
		return &Store{}, err
	}
	store := &Store{
		db:    db,
		cache: cache,
	}
	fillCache(store, size)
	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Orders() []string {
	rows, err := s.db.Query(`
	SELECT order_uid
	FROM orders
	`)
	if err != nil {
		fmt.Printf("error querying order uids: %v", err)
		return []string{}
	}
	uids := []string{}
	for rows.Next() {
		var id string
		err := rows.Scan(&id)
		if err != nil {
			fmt.Printf("error scanning order uids: %v", err)
			return []string{}
		}
		uids = append(uids, id)
	}
	err = rows.Err()
	if err != nil {
		fmt.Printf("error after scanning order uids: %v", err)
		return []string{}
	}
	return uids
}

func (s *Store) Order(orderUID string) (Order, error) {
	if order, exists := s.cache.Get(orderUID); exists {
		return order, nil
	}
	row := s.db.QueryRow(`
	SELECT 
		o.track_number,
		o.entry,
		o.locale,
		o.internal_signature,
		o.customer_id,
		o.delivery_service,
		o.shardkey,
		o.sm_id,
		o.date_created,
		o.oof_shard,
		d.name, 
		d.phone, 
		d.zip, 
		d.city, 
		d.address, 
		d.region, 
		d.email,
		p.transaction, 
		p.request_id, 
		p.currency, 
		p.provider, 
		p.amount, 
		p.payment_dt, 
		p.bank, 
		p.delivery_cost, 
		p.goods_total, 
		p.custom_fee
	FROM orders o
	LEFT JOIN deliveries d ON d.order_uid = o.order_uid
	LEFT JOIN payments p ON p.order_uid = o.order_uid
	WHERE o.order_uid = $1
	`, orderUID)
	var o Order
	o.OrderUid = orderUID
	err := row.Scan(
		&o.TrackNumber,
		&o.Entry,
		&o.Locale,
		&o.InternalSignature,
		&o.CustomerId,
		&o.DeliveryService,
		&o.Shardkey,
		&o.SmId,
		&o.DateCreated,
		&o.OofShard,
		&o.Delivery.Name,
		&o.Delivery.Phone,
		&o.Delivery.Zip,
		&o.Delivery.City,
		&o.Delivery.Address,
		&o.Delivery.Region,
		&o.Delivery.Email,
		&o.Payment.Transaction,
		&o.Payment.RequestId,
		&o.Payment.Currency,
		&o.Payment.Provider,
		&o.Payment.Amount,
		&o.Payment.PaymentDt,
		&o.Payment.Bank,
		&o.Payment.DeliveryCost,
		&o.Payment.GoodsTotal,
		&o.Payment.CustomFee,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return o, fmt.Errorf("order (%s) not found", orderUID)
		} else {
			return o, fmt.Errorf("failed to scan order (%s): %w", orderUID, err)
		}
	}
	o.Items, err = s.Items(orderUID)
	if err != nil {
		return o, fmt.Errorf("failed to scan items (while creating order): %v", err)
	}

	s.cache.Set(orderUID, o)
	return o, nil
}

func (s *Store) Delivery(orderUID string) (Delivery, error) {
	row := s.db.QueryRow(`
	SELECT name, phone, zip, city, address, region, email
	FROM deliveries
	WHERE order_uid = $1
    `, orderUID)

	var d Delivery
	err := row.Scan(
		&d.Name,
		&d.Phone,
		&d.Zip,
		&d.City,
		&d.Address,
		&d.Region,
		&d.Email,
	)
	return d, err
}

func (s *Store) Payment(orderUID string) (Payment, error) {
	var p Payment
	row := s.db.QueryRow(`
		SELECT 
			transaction, 
			request_id, 
			currency, 
			provider, 
			amount, 
			payment_dt, 
			bank, 
			delivery_cost, 
			goods_total, 
			custom_fee
		FROM payments
		WHERE order_uid = $1
	`, orderUID)

	err := row.Scan(
		&p.Transaction,
		&p.RequestId,
		&p.Currency,
		&p.Provider,
		&p.Amount,
		&p.PaymentDt,
		&p.Bank,
		&p.DeliveryCost,
		&p.GoodsTotal,
		&p.CustomFee,
	)
	return p, err
}

func (s *Store) Items(orderUID string) ([]Item, error) {
	rows, err := s.db.Query(`
		SELECT
			chrt_id,
			track_number,
			price,
			rid,
			name,
			sale,
			size,
			total_price,
			nm_id,
			brand,
			status
		FROM items
		WHERE order_uid = $1
	`, orderUID)
	if err != nil {
		return []Item{}, err
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var it Item
		err := rows.Scan(
			&it.ChrtId,
			&it.TrackNumber,
			&it.Price,
			&it.Rid,
			&it.Name,
			&it.Sale,
			&it.Size,
			&it.TotalPrice,
			&it.Nm_id,
			&it.Brand,
			&it.Status,
		)
		if err != nil {
			return items, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return items, fmt.Errorf("row error whilte reading items: %v", err)
	}
	return items, nil
}

func insertError(tableName string, err error) error {
	return fmt.Errorf("failed to insert data into table `%s`: %w", tableName, err)
}

const (
	UniqueViolationErr = pq.ErrorCode("23505")
)

func (s *Store) insertOrderTransaction(o Order) error {
	p := &o.Payment
	d := &o.Delivery
	its := &o.Items
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`
		INSERT INTO orders (
			order_uid,
			track_number,
			entry,
			locale,
			internal_signature,
			customer_id,
			delivery_service,
			shardkey,
			sm_id,
			date_created,
			oof_shard
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
`,
		o.OrderUid,
		o.TrackNumber,
		o.Entry,
		o.Locale,
		o.InternalSignature,
		o.CustomerId,
		o.DeliveryService,
		o.Shardkey,
		o.SmId,
		o.DateCreated,
		o.OofShard)

	if utils.IsErrorCode(err, UniqueViolationErr) {
		return nil
	}
	if err != nil {
		return insertError("orders", err)
	}

	_, err = tx.Exec(`
		INSERT INTO payments (
			order_uid,
			transaction,
			request_id,
			currency,
			provider,
			amount,
			payment_dt,
			bank,
			delivery_cost,
			goods_total,
			custom_fee
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
`,
		o.OrderUid,
		p.Transaction,
		p.RequestId,
		p.Currency,
		p.Provider,
		p.Amount,
		p.PaymentDt,
		p.Bank,
		p.DeliveryCost,
		p.GoodsTotal,
		p.CustomFee)
	if err != nil {
		return insertError("payments", err)
	}
	_, err = tx.Exec(`
		INSERT INTO deliveries (
			order_uid,
			name,
			phone,
			zip,
			city,
			address,
			region,
			email
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`,
		o.OrderUid,
		d.Name,
		d.Phone,
		d.Zip,
		d.City,
		d.Address,
		d.Region,
		d.Email)
	if err != nil {
		return insertError("deliveries", err)
	}
	for _, i := range *its {
		_, err = tx.Exec(`
			INSERT INTO items (
				order_uid,
				chrt_id,
				track_number,
				price,
				rid,
				name,
				sale,
				size,
				total_price,
				nm_id,
				brand,
				status
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`,
			o.OrderUid,
			i.ChrtId,
			i.TrackNumber,
			i.Price,
			i.Rid,
			i.Name,
			i.Sale,
			i.Size,
			i.TotalPrice,
			i.Nm_id,
			i.Brand,
			i.Status,
		)
		if err != nil {
			return insertError("items", err)
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (s *Store) InsertOrder(o Order) error {
	err := s.insertOrderTransaction(o)
	if err != nil {
		return err
	}
	s.cache.Set(o.OrderUid, o)
	return nil
}

func (s *Store) Clear() {
	s.db.Exec("DELETE FROM orders")
}
