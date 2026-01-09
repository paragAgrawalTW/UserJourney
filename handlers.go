package main

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

func getStateMessage(currentState JourneyState, requiredState JourneyState) string {
	if currentState == StateCompleted {
		return "Journey already completed"
	}

	stateMessages := map[JourneyState]string{
		StatePanPending:     "Please submit PAN first",
		StateDobPending:     "Please submit DOB first",
		StateAddressPending: "Please submit Address first",
	}

	if currentState == requiredState {
		return fmt.Sprintf("Already at %s step", requiredState)
	}

	return stateMessages[currentState]
}

func StartJourneyHandler(c *fiber.Ctx) error {
	var req StartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Mobile == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Mobile number is required",
		})
	}

	if len(req.Mobile) < 10 || len(req.Mobile) > 15 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Mobile number must be between 10 and 15 digits",
		})
	}

	journey, err := CreateOrGetJourney(req.Mobile)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to start journey",
		})
	}

	return c.Status(fiber.StatusOK).JSON(journey.ToResponse())
}

func SubmitPANHandler(c *fiber.Ctx) error {
	var req PANRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Mobile == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Mobile number is required",
		})
	}

	if req.PAN == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "PAN is required",
		})
	}

	if len(req.PAN) != 10 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "PAN must be exactly 10 characters",
		})
	}

	journey, err := UpdatePAN(req.Mobile, req.PAN)
	if err != nil {
		existingJourney, fetchErr := GetJourneyByMobile(req.Mobile)
		if fetchErr == nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":        getStateMessage(existingJourney.State, StatePanPending),
				"currentState": existingJourney.State,
				"nextStep":     existingJourney.State.NextStep(),
			})
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Journey not found. Please start the journey first",
		})
	}

	return c.Status(fiber.StatusOK).JSON(journey.ToResponse())
}

func SubmitDOBHandler(c *fiber.Ctx) error {
	var req DOBRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Mobile == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Mobile number is required",
		})
	}

	if req.DOB == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "DOB is required",
		})
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid DOB format. Use YYYY-MM-DD",
		})
	}

	journey, err := UpdateDOB(req.Mobile, dob)
	if err != nil {
		existingJourney, fetchErr := GetJourneyByMobile(req.Mobile)
		if fetchErr == nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":        getStateMessage(existingJourney.State, StateDobPending),
				"currentState": existingJourney.State,
				"nextStep":     existingJourney.State.NextStep(),
			})
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Journey not found. Please start the journey first",
		})
	}

	return c.Status(fiber.StatusOK).JSON(journey.ToResponse())
}

func SubmitAddressHandler(c *fiber.Ctx) error {
	var req AddressRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Mobile == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Mobile number is required",
		})
	}

	if req.Address == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Address is required",
		})
	}

	if len(req.Address) > 500 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Address must not exceed 500 characters",
		})
	}

	journey, err := UpdateAddress(req.Mobile, req.Address)
	if err != nil {
		existingJourney, fetchErr := GetJourneyByMobile(req.Mobile)
		if fetchErr == nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":        getStateMessage(existingJourney.State, StateAddressPending),
				"currentState": existingJourney.State,
				"nextStep":     existingJourney.State.NextStep(),
			})
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Journey not found. Please start the journey first",
		})
	}

	return c.Status(fiber.StatusOK).JSON(journey.ToResponse())
}

func GetJourneyStatusHandler(c *fiber.Ctx) error {
	mobile := c.Params("mobile")

	if mobile == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Mobile number is required",
		})
	}

	journey, err := GetJourneyByMobile(mobile)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Journey not found for this mobile number",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch journey status",
		})
	}

	return c.Status(fiber.StatusOK).JSON(journey.ToResponse())
}
