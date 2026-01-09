package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/microsoft/go-mssqldb"
)

var db *sql.DB

func InitDB(connectionString string) error {
	var err error
	db, err = sql.Open("sqlserver", connectionString)
	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}

	if err = db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connection established successfully")
	return nil
}

func CloseDB() {
	if db != nil {
		db.Close()
	}
}

func scanJourney(rows *sql.Rows) (*UserJourney, error) {
	journey := &UserJourney{}
	err := rows.Scan(
		&journey.ID,
		&journey.Mobile,
		&journey.PAN,
		&journey.DOB,
		&journey.Address,
		&journey.State,
		&journey.CreatedAt,
		&journey.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return journey, nil
}

func scanJourneys(rows *sql.Rows) ([]*UserJourney, error) {
	var journeys []*UserJourney
	for rows.Next() {
		journey, err := scanJourney(rows)
		if err != nil {
			return nil, err
		}
		journeys = append(journeys, journey)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return journeys, nil
}

func CreateOrGetJourney(mobile string) (*UserJourney, error) {
	journey, err := GetJourneyByMobile(mobile)
	if err == nil {
		return journey, nil
	}

	if err == sql.ErrNoRows {
		return CreateJourney(mobile)
	}

	return nil, err
}

func CreateJourney(mobile string) (*UserJourney, error) {
	query := `
		INSERT INTO user_journeys (mobile, state, created_at, updated_at)
		OUTPUT INSERTED.id, INSERTED.mobile, INSERTED.pan, INSERTED.dob, INSERTED.address, INSERTED.state, INSERTED.created_at, INSERTED.updated_at
		VALUES (@p1, @p2, @p3, @p4)
	`

	now := time.Now()

	rows, err := db.Query(query, mobile, StatePanPending, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to create journey: %w", err)
	}
	defer rows.Close()

	journeys, err := scanJourneys(rows)
	if err != nil {
		return nil, fmt.Errorf("failed to scan journey: %w", err)
	}

	if len(journeys) == 0 {
		return nil, sql.ErrNoRows
	}

	return journeys[0], nil
}

func GetJourneyByMobile(mobile string) (*UserJourney, error) {
	query := `
		SELECT id, mobile, pan, dob, address, state, created_at, updated_at
		FROM user_journeys
		WHERE mobile = @p1
	`

	rows, err := db.Query(query, mobile)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	journeys, err := scanJourneys(rows)
	if err != nil {
		return nil, err
	}

	if len(journeys) == 0 {
		return nil, sql.ErrNoRows
	}

	return journeys[0], nil
}

func UpdatePAN(mobile string, pan string) (*UserJourney, error) {
	query := `
		UPDATE user_journeys
		SET pan = @p1, state = @p2, updated_at = @p3
		OUTPUT INSERTED.id, INSERTED.mobile, INSERTED.pan, INSERTED.dob, INSERTED.address, INSERTED.state, INSERTED.created_at, INSERTED.updated_at
		WHERE mobile = @p4 AND state = @p5
	`

	rows, err := db.Query(query, pan, StateDobPending, time.Now(), mobile, StatePanPending)
	if err != nil {
		return nil, fmt.Errorf("failed to update PAN: %w", err)
	}
	defer rows.Close()

	journeys, err := scanJourneys(rows)
	if err != nil {
		return nil, fmt.Errorf("failed to scan journey: %w", err)
	}

	if len(journeys) == 0 {
		return nil, fmt.Errorf("journey not found or not in correct state for PAN submission")
	}

	return journeys[0], nil
}

func UpdateDOB(mobile string, dob time.Time) (*UserJourney, error) {
	query := `
		UPDATE user_journeys
		SET dob = @p1, state = @p2, updated_at = @p3
		OUTPUT INSERTED.id, INSERTED.mobile, INSERTED.pan, INSERTED.dob, INSERTED.address, INSERTED.state, INSERTED.created_at, INSERTED.updated_at
		WHERE mobile = @p4 AND state = @p5
	`

	rows, err := db.Query(query, dob, StateAddressPending, time.Now(), mobile, StateDobPending)
	if err != nil {
		return nil, fmt.Errorf("failed to update DOB: %w", err)
	}
	defer rows.Close()

	journeys, err := scanJourneys(rows)
	if err != nil {
		return nil, fmt.Errorf("failed to scan journey: %w", err)
	}

	if len(journeys) == 0 {
		return nil, fmt.Errorf("journey not found or not in correct state for DOB submission")
	}

	return journeys[0], nil
}

func UpdateAddress(mobile string, address string) (*UserJourney, error) {
	query := `EXEC sp_update_address @mobile = @p1, @address = @p2`

	rows, err := db.Query(query, mobile, address)
	if err != nil {
		return nil, fmt.Errorf("failed to update Address: %w", err)
	}
	defer rows.Close()

	journeys, err := scanJourneys(rows)
	if err != nil {
		return nil, fmt.Errorf("failed to scan journey: %w", err)
	}

	if len(journeys) == 0 {
		return nil, fmt.Errorf("journey not found or not in correct state for Address submission")
	}

	return journeys[0], nil
}
