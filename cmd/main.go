package main

var cassDB Client
cassDB, err = db.NewClient(ctx, 5, cfg)
defer cassDB.Close()
