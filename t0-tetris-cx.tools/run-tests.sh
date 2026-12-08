#!/bin/sh
# run-tests.sh tests the CX Tetris of t0-tetris-cx against the Go reference,
# termanim tetris (github.com/0magnet/termanim/tetris, ReplayFramesText).
# Each NAME.moves.txt in t0-tetris-cx.test is replayed twice, and both runs
# must equal NAME.expected-output.txt, which the Go reference wrote. Then
# one game is played live, its keys typed on the terminal input a line at a
# time and recorded with ++record, and the recording is replayed twice: the
# live run and both replays must equal the expected output, and the
# recording must equal the move file the keys came from.
# cx is $CX, else built from SKYCOIN_CX_DIR, else the version go.mod pins.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
build=$root/build/microagents
mkdir -p "$build"
export GOWORK=off
if [ -n "${CX:-}" ]; then
	cx=$CX
elif [ -n "${SKYCOIN_CX_DIR:-}" ]; then
	(cd "$SKYCOIN_CX_DIR" && go build -o "$build/cx" .) || exit 1
	cx=$build/cx
else
	(cd "$root" && go build -o "$build/cx" github.com/skycoin/skycoin-cx) || exit 1
	cx=$build/cx
fi

# CX opens files only below the folder it runs, so the program and its move
# files are copied into one.
run=$build/tetris-test
rm -rf "$run"
cp -R "$root/t0-tetris-cx" "$run" || exit 1
cp "$root"/t0-tetris-cx.test/*.moves.txt "$run/" || exit 1

failed=0

# resultReport NAME EXIT OUT EXPECTED ERR prints PASS when the run exited 0
# with the expected bytes and FAIL otherwise.
resultReport() {
	if [ "$2" -eq 0 ] && cmp -s "$3" "$4"; then
		echo "PASS $1: $(wc -c < "$3") bytes equal to the expected output"
	else
		echo "FAIL $1: exit $2, $(grep -m1 . "$5" 2>/dev/null || cmp "$3" "$4" 2>&1 | head -1)"
		failed=1
	fi
}

for moves in "$root"/t0-tetris-cx.test/*.moves.txt; do
	name=$(basename "$moves" .moves.txt)
	expected=$root/t0-tetris-cx.test/$name.expected-output.txt
	for replay in 1 2; do
		(cd "$run" && "$cx" --enable=file,cipher . "++moves=$name.moves.txt" > "$name.replay$replay.out" 2> "$name.replay$replay.err")
		resultReport "tetris/$name replay $replay" $? "$run/$name.replay$replay.out" "$expected" "$run/$name.replay$replay.err"
	done
done

# The live game: the moves of autoplay-seed-1 typed twenty keys to a line.
name=autoplay-seed-1
expected=$root/t0-tetris-cx.test/$name.expected-output.txt
seed=$(head -n 1 "$run/$name.moves.txt")
sed -n 2p "$run/$name.moves.txt" | fold -w 20 > "$run/live.keys.txt"
(cd "$run" && "$cx" --enable=file,cipher . "++seed=$seed" ++record=live.moves.txt < live.keys.txt > live.out 2> live.err)
resultReport "tetris/live $name" $? "$run/live.out" "$expected" "$run/live.err"
if cmp -s "$run/live.moves.txt" "$run/$name.moves.txt"; then
	echo "PASS tetris/live $name: the recording equals the moves typed"
else
	echo "FAIL tetris/live $name: the recording differs from the moves typed"
	failed=1
fi
for replay in 1 2; do
	(cd "$run" && "$cx" --enable=file,cipher . ++moves=live.moves.txt > "live.replay$replay.out" 2> "live.replay$replay.err")
	resultReport "tetris/live $name replay $replay" $? "$run/live.replay$replay.out" "$expected" "$run/live.replay$replay.err"
done
exit $failed
