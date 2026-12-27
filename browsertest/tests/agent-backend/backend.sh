#!/bin/sh
# Starts backendstore serve for the page, with a key that is not real, in
# front of the stand-in model of backendstore stub. Stops both with "stop".
set -e

# address_wait FILE waits up to 10 seconds for a server to write its address.
address_wait() {
	tries=0
	while [ ! -s "$1" ]; do
		tries=$((tries + 1))
		[ "$tries" -lt 100 ] || { cat ./*.log >&2; exit 1; }
		sleep 0.1
	done
}

case "$1" in
start)
	printf 'not-a-real-key-7f3a91' > key.txt
	"$BACKENDSTORE" stub -address-file stub.txt > stub.log 2>&1 &
	address_wait stub.txt
	"$BACKENDSTORE" serve -memo=false -allow-origin "$PAGE_ORIGIN" -api-key-file key.txt \
		-upstream "$(cat stub.txt)" -tape tape.txt -address-file serve.txt > serve.log 2>&1 &
	address_wait serve.txt
	mkdir page
	cp serve.txt page/
	;;
stop)
	"$BACKENDSTORE" stop -url "$(cat serve.txt)"
	"$BACKENDSTORE" stop -url "$(cat stub.txt)"
	;;
esac
