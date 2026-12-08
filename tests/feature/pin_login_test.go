package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOperatorsCanLogInWithTheirPin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	hash := models.HashPin(client.Context(), "2026")
	user.PinHash = &hash
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.Post("/login/pin", url.Values{"pin": {"2026"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestAWrongPinIsRejected(t *testing.T) {
	client := tests.New(t)

	client.Post("/login/pin", url.Values{"pin": {"9999"}}).
		AssertInvalid("pin").
		AssertGuest()
}

func TestThePinMustHaveFourDigits(t *testing.T) {
	client := tests.New(t)

	client.Post("/login/pin", url.Values{"pin": {"12a"}}).AssertInvalid("pin")
}

func TestInactiveOperatorsCannotUseTheirPin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Inactivo))
	hash := models.HashPin(client.Context(), "4321")
	user.PinHash = &hash
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.Post("/login/pin", url.Values{"pin": {"4321"}}).
		AssertInvalid("pin").
		AssertGuest()
}

func TestPinAttemptsAreThrottled(t *testing.T) {
	client := tests.New(t)

	for range 5 {
		client.Post("/login/pin", url.Values{"pin": {"0000"}})
	}

	client.Post("/login/pin", url.Values{"pin": {"0000"}}).
		AssertInvalidMessage("pin", "Demasiados intentos")
}
