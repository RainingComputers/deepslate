package inspector

import "embed"

//go:embed vendor/* templates/*
var content embed.FS
