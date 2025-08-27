pid_file = backend.pid
log_file = backend.log
bin = pinspire_backend 

.PHONY: run status kill

run:
	go build -o $(bin) main.go
	- kill $$(cat $(pid_file)) 2>/dev/null || true
	nohup ./$(bin) > $(log_file) 2>&1 & echo $$! > $(pid_file)

status:
	cat $(pid_file)
	ps -p $$(cat $(pid_file))

kill:
	kill $$(cat $(pid_file))
	: > $(pid_file)