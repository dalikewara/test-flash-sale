package main

import (
	"context"

	"github.com/dalikewara/test-flash-sale/common"
	"github.com/dalikewara/test-flash-sale/features/coupon"
	"github.com/dalikewara/test-flash-sale/features/couponClaim"
)

func main() {
	ctx := context.Background()

	// Configs

	envCfg, err := common.NewEnv()
	if err != nil {
		panic(err)
	}

	// Clients

	fiberApp := common.NewFiberApp()

	pgxPoolClient, err := common.NewPGXPoolClientCtx(ctx, envCfg.DBHost, envCfg.DBPort, envCfg.DBUsername, envCfg.DBPassword,
		envCfg.DBDatabase, envCfg.DBSchema)
	if err != nil {
		panic(err)
	}

	// Migration

	_ = common.PGXPoolMigrationCtx(ctx, pgxPoolClient, "migration/database.sql")

	// Repositories

	couponRepoPGXPool := coupon.NewRepositoryPGXPool(pgxPoolClient)
	couponClaimRepoPGXPool := couponClaim.NewRepositoryPGXPool(pgxPoolClient)

	// Use cases

	couponUseCaseV1 := coupon.NewUseCaseV1(couponRepoPGXPool, couponClaimRepoPGXPool)
	couponClaimUseCaseV1 := couponClaim.NewUseCaseV1(couponClaimRepoPGXPool)

	// Http services

	couponHttpServiceFiberV1 := coupon.NewHttpServiceFiberV1(couponUseCaseV1)
	couponClaimHttpServiceFiberV1 := couponClaim.NewHttpServiceFiberV1(couponClaimUseCaseV1)

	// Http routes

	common.FiberSetup(fiberApp, "/health")

	fiberApp.Get("/api/coupons/:name", couponHttpServiceFiberV1.GetDetail)
	fiberApp.Post("/api/coupons", couponHttpServiceFiberV1.Create)
	fiberApp.Post("/api/coupons/claim", couponClaimHttpServiceFiberV1.Claim)

	// Serves

	if err = common.FiberServe(fiberApp, envCfg.RESTPort); err != nil {
		panic(err)
	}
}
