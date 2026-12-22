package seeders

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "admin", Run: admin, WithoutEvents: true},
	{Name: "plans", Run: plans, WithoutEvents: true},
}

func plans(ctx context.Context) error {
	defaults := []models.SubscriptionPlan{
		{Name: "1 month", BillingPeriod: models.BillingMonthly, DurationMonths: 1, MaxProfiles: 3, Amount: 5000, Currency: "MMK", IsActive: true},
		{Name: "3 months", BillingPeriod: models.BillingQuarterly, DurationMonths: 3, MaxProfiles: 3, Amount: 13000, Currency: "MMK", IsActive: true},
		{Name: "6 months", BillingPeriod: models.BillingSemiannual, DurationMonths: 6, MaxProfiles: 3, Amount: 25000, Currency: "MMK", IsActive: true},
		{Name: "12 months", BillingPeriod: models.BillingAnnual, DurationMonths: 12, MaxProfiles: 5, Amount: 45000, Currency: "MMK", IsActive: true},
	}
	for _, plan := range defaults {
		plan.Entitlements = db.JSON[models.PlanEntitlements]{V: models.DefaultPlanEntitlements()}
		if _, _, err := model.FirstOrCreate[models.SubscriptionPlan](ctx,
			db.Values{"name": plan.Name, "duration_months": plan.DurationMonths},
			db.Values{"amount": plan.Amount, "currency": plan.Currency, "is_active": plan.IsActive, "max_profiles": plan.MaxProfiles, "billing_period": plan.BillingPeriod, "entitlements": plan.Entitlements},
		); err != nil {
			return fmt.Errorf("seed subscription plan %q: %w", plan.Name, err)
		}
	}
	return nil
}

func admin(ctx context.Context) error {
	if config.From(ctx).App.Env == config.Production {
		return fmt.Errorf("the default admin seeder is for local development only")
	}

	password, err := hash.Make(ctx, "password1234")
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	_, _, err = model.UpdateOrCreate[models.User](ctx,
		db.Values{"email": "admin@example.com"},
		db.Values{"name": "Admin", "password": password, "role": models.RolePlatformOwner},
	)
	if err != nil {
		return fmt.Errorf("save admin account: %w", err)
	}

	return nil
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})

	return err
}
