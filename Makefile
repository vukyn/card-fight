# Makefile for card-fight
DEBUG=false

run:
	go run main.go -debug=$(DEBUG)
	